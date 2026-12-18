//go:build integration

package app

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/handler"
)

const scenariosDir = "../../../graph-admin-api/scenarios"

type scenario struct {
	Events   []json.RawMessage `json:"events"`
	Expected struct {
		Groups []struct {
			Scheme           string                    `json:"scheme"`
			MemberAccountIDs []string                  `json:"member_account_ids"`
			EventIDs         []string                  `json:"event_ids"`
			RiskScore        int                       `json:"risk_score"`
			RiskLevel        string                    `json:"risk_level"`
			RiskParts        map[string]map[string]int `json:"risk_parts"`
		} `json:"groups"`
	} `json:"expected"`
}

type scenarioEvent struct {
	EventID    string    `json:"event_id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Amount     int64     `json:"amount"`
}

type storedGroup struct {
	Scheme        string
	Members       []string
	Events        []string
	FirstEventAt  time.Time
	LastEventAt   time.Time
	AccountsCount int
	TotalAmount   int64
	IsFrozen      bool
	Risk          storedRisk
}

type storedRisk struct {
	Score int
	Level string
	Parts map[string]int
}

func farmRisk(score int, level string, speed, clients, collector int) storedRisk {
	return storedRisk{
		Score: score,
		Level: level,
		Parts: map[string]int{"scheme": 50, "speed": speed, "clients": clients, "collector": collector},
	}
}

func TestGroups_Scenarios(t *testing.T) {
	scenarios := []string{
		"device_farm",
		"without_group",
		"shared_address",
		"shared_address_three_clients",
		"farm_and_address",
		"fast_chain",
		"fast_chain_two_transfers",
		"farm_and_chain",
	}

	for _, name := range scenarios {
		t.Run(name, func(t *testing.T) {
			sc := loadScenario(t, name)

			clearEventTables(t)
			playScenario(t, sc)

			require.ElementsMatch(t, expectedGroups(t, sc), storedGroups(t))
		})
	}
}

func TestGroups_ScenarioReplayOnEmptyDatabaseGivesSameGroup(t *testing.T) {
	sc := loadScenario(t, "device_farm")

	clearEventTables(t)
	playScenario(t, sc)

	first := storedGroups(t)
	require.Len(t, first, 1)

	clearEventTables(t)
	playScenario(t, sc)

	require.Equal(t, first, storedGroups(t))
}

func TestGroups_ScenarioInReverseOrderGivesSameGroup(t *testing.T) {
	sc := loadScenario(t, "device_farm")
	slices.Reverse(sc.Events)

	clearEventTables(t)
	playScenario(t, sc)

	require.Equal(t, expectedGroups(t, sc), storedGroups(t))
}

func TestGroups_AddressReverseOrderAndFeatures(t *testing.T) {
	sc := loadScenario(t, "shared_address")
	slices.Reverse(sc.Events)

	clearEventTables(t)
	playScenario(t, sc)

	require.Equal(t, expectedGroups(t, sc), storedGroups(t))

	var groupID string
	require.NoError(t, testPool.QueryRow(t.Context(), "SELECT id::text FROM groups WHERE scheme = 'address'").Scan(&groupID))

	var card handler.Group
	require.Equal(t, http.StatusOK, getJSON(t, groupsPath+"/"+groupID, &card))
	require.Equal(t, &domain.AddressFeatures{
		ClientsCount: 4,
		DevicesCount: 3,
		BurstMinutes: 10,
	}, card.Features.Address)
	require.NotNil(t, card.RiskParts.Address)
	require.Equal(t, 5, card.RiskParts.Address.Devices)
}

func TestGroups_FarmGrowsUntilFrozen(t *testing.T) {
	clearEventTables(t)

	putLogins(t, "dev-farm", 0, "a", "b")
	require.Empty(t, storedGroups(t))

	putLogins(t, "dev-farm", 2, "c")
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c"}, onlyGroup(t).Members)
	require.Equal(t, farmRisk(70, "medium", 20, 0, 0), onlyGroup(t).Risk)

	putLogins(t, "dev-farm", 3, "d")
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-d"}, onlyGroup(t).Members)
	require.Equal(t, farmRisk(75, "high", 20, 5, 0), onlyGroup(t).Risk)

	var (
		groupID        string
		storedFeatures []byte
	)
	require.NoError(t, testPool.QueryRow(t.Context(), "SELECT id::text, features FROM groups").Scan(&groupID, &storedFeatures))
	require.JSONEq(t, `{"farm":{"clients_count":4}}`, string(storedFeatures))

	var card handler.Group
	require.Equal(t, http.StatusOK, getJSON(t, groupsPath+"/"+groupID, &card))
	require.Equal(t, &domain.FarmFeatures{ClientsCount: 4}, card.Features.Farm)
	require.NotNil(t, card.RiskParts.Farm)
	require.Equal(t, 5, card.RiskParts.Farm.Clients)

	putLogins(t, "dev-other", 3+24*60+1, "x")
	require.True(t, onlyGroup(t).IsFrozen)

	putLogins(t, "dev-farm", 3+24*60+2, "e")
	require.Len(t, storedGroups(t), 1)
	require.Equal(t, farmRisk(75, "high", 20, 5, 0), onlyGroup(t).Risk)
}

func TestGroups_FarmFreezesOnlyFarmGroups(t *testing.T) {
	clearEventTables(t)
	insertTestGroup(t, testGroupID, domain.GroupSchemeFarm)
	insertTestGroup(t, testRingGroupID, domain.GroupSchemeRing)

	putLogins(t, "dev-other", 0, "x")

	frozen := make(map[string]bool)
	for _, group := range storedGroups(t) {
		frozen[group.Scheme] = group.IsFrozen
	}

	require.Equal(t, map[string]bool{"farm": true, "ring": false}, frozen)
}

func TestGroups_FarmRiskGrowsWhenCollectorAppears(t *testing.T) {
	clearEventTables(t)

	putLogins(t, "dev-farm", 0, "a", "b", "c")
	require.Equal(t, farmRisk(70, "medium", 20, 0, 0), onlyGroup(t).Risk)

	putTransferToCollector(t, 3, "a")
	require.Equal(t, farmRisk(70, "medium", 20, 0, 0), onlyGroup(t).Risk)

	putTransferToCollector(t, 4, "b")
	require.Equal(t, farmRisk(80, "high", 20, 0, 10), onlyGroup(t).Risk)
}

func addressRisk(score int, level string, speed, clients, devices, burst int) storedRisk {
	return storedRisk{
		Score: score,
		Level: level,
		Parts: map[string]int{"scheme": 40, "speed": speed, "clients": clients, "devices": devices, "burst": burst},
	}
}

func TestGroups_AddressIgnoresRingTransfers(t *testing.T) {
	sc := loadScenario(t, "address_and_ring")

	clearEventTables(t)
	playScenario(t, sc)

	onlyAddress := func(groups []storedGroup) []storedGroup {
		return slices.DeleteFunc(groups, func(group storedGroup) bool {
			return group.Scheme != string(domain.GroupSchemeAddress)
		})
	}

	require.Equal(t, onlyAddress(expectedGroups(t, sc)), onlyAddress(storedGroups(t)))
}

func TestGroups_AddressGrowsUntilFrozen(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "a", "b", "c", "d")
	putTransferToCollector(t, 5, "a")
	require.Empty(t, storedGroups(t))

	putTransferToCollector(t, 6, "b")
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-collector", "acc-d"}, onlyGroup(t).Members)
	require.Equal(t, addressRisk(75, "high", 20, 0, 5, 10), onlyGroup(t).Risk)
	requireAddressFeatures(t, `{"address":{"clients_count":4,"devices_count":4,"burst_minutes":3}}`)

	putCrowdLogins(t, 20, "e")
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-collector", "acc-d", "acc-e"}, onlyGroup(t).Members)
	require.Equal(t, addressRisk(80, "high", 15, 10, 10, 5), onlyGroup(t).Risk)
	requireAddressFeatures(t, `{"address":{"clients_count":5,"devices_count":5,"burst_minutes":20}}`)

	putTransferToCollector(t, 40, "e")
	require.Contains(t, onlyGroup(t).Events, "transfer-e")
	require.Equal(t, addressRisk(75, "high", 10, 10, 10, 5), onlyGroup(t).Risk)

	putLogins(t, "dev-other", 40+24*60+1, "x")
	frozen := onlyGroup(t)
	require.True(t, frozen.IsFrozen)

	putCrowdLogins(t, 30, "f")
	putTransferToCollector(t, 41, "f")
	require.Equal(t, frozen, onlyGroup(t))
}

func TestGroups_AddressFrozenEventsDoNotCountForNewGroup(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "a", "b", "c", "d")
	putTransferToCollector(t, 5, "a")
	putTransferToCollector(t, 6, "b")

	_, err := testPool.Exec(t.Context(), "UPDATE groups SET is_frozen = TRUE")
	require.NoError(t, err)

	putCrowdLogins(t, 10, "e", "f", "g")
	putTransferToCollector(t, 14, "e")
	putTransferToCollector(t, 15, "f")
	putTransferToCollector(t, 16, "c")
	require.Len(t, storedGroups(t), 1)

	putCrowdLogins(t, 20, "h")

	groups := storedGroups(t)
	require.Len(t, groups, 2)
	require.Equal(t, []string{"acc-collector", "acc-e", "acc-f", "acc-g", "acc-h"}, groups[1].Members)
	require.Equal(t, []string{"login-e", "login-f", "login-g", "login-h", "transfer-e", "transfer-f"}, groups[1].Events)
}

func TestGroups_AddressFrozenTransferDoesNotMakeCollector(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "a", "b", "c", "d")
	putTransferToCollector(t, 5, "a")
	putTransferToCollector(t, 6, "b")

	_, err := testPool.Exec(t.Context(), "UPDATE groups SET is_frozen = TRUE")
	require.NoError(t, err)

	require.Equal(t, http.StatusCreated, putEvent(t, loginsPath+"login-a-again", deviceLogin("dev-a", 4, "a")))
	putCrowdLogins(t, 10, "e", "f", "g")
	putTransferToCollector(t, 14, "e")
	require.Len(t, storedGroups(t), 1)
}

func TestGroups_AddressRequiresCollector(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "a", "b", "c", "d")
	putTransferToCollector(t, 5, "a")

	require.Empty(t, storedGroups(t))
}

func TestGroups_AddressSkipsCandidateWithoutCollector(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "q", "r", "s", "w")
	putCrowdLogins(t, 120, "a", "b", "c", "d")
	putTransferToCollector(t, 130, "a")
	putTransferToCollector(t, 131, "b")

	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-collector", "acc-d"}, onlyGroup(t).Members)
}

func TestGroups_AddressPrefersCrowdOverEarlierStranger(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "stranger")
	putCrowdLogins(t, 15, "a", "b", "c")
	putCrowdLogins(t, 65, "d")

	for minute, client := range []string{"a", "b", "c", "d"} {
		putTransferToCollector(t, 70+minute, client)
	}

	group := onlyGroup(t)
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-collector", "acc-d"}, group.Members)
	require.Contains(t, group.Events, "transfer-d")
	requireAddressFeatures(t, `{"address":{"clients_count":4,"devices_count":4,"burst_minutes":50}}`)
}

func TestGroups_AddressFindsNestedCrowdAfterLateTransfer(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "stranger")
	putCrowdLogins(t, 10, "a", "b", "c", "d")
	putTransferToCollector(t, 24*60+5, "a")
	require.Empty(t, storedGroups(t))

	putTransferToCollector(t, 20, "b")

	group := onlyGroup(t)
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-collector", "acc-d"}, group.Members)
	require.Equal(t, []string{"login-a", "login-b", "login-c", "login-d", "transfer-a", "transfer-b"}, group.Events)
}

func TestGroups_AddressDoesNotMergeDistantCrowds(t *testing.T) {
	clearEventTables(t)

	putCrowdLogins(t, 0, "a", "b", "c", "d")
	putCrowdLogins(t, 300, "e", "f", "g", "h")
	putTransferToCollector(t, 310, "e")
	putTransferToCollector(t, 311, "f")

	opened := onlyGroup(t)
	require.Equal(t, []string{"acc-collector", "acc-e", "acc-f", "acc-g", "acc-h"}, opened.Members)

	putTransferToCollector(t, 360, "a")
	putTransferToCollector(t, 361, "b")
	putTransferToCollector(t, 362, "c")
	require.Equal(t, opened, onlyGroup(t))
}

func TestGroups_ChainFreezesAndFrozenTransfersDoNotCountForNewGroup(t *testing.T) {
	clearEventTables(t)

	putTransfer(t, "tr-1", 0, "a", "b", 10000)
	putTransfer(t, "tr-2", 2, "b", "c", 9800)
	putTransfer(t, "tr-3", 4, "c", "d", 9600)

	require.False(t, onlyGroup(t).IsFrozen)

	putLogins(t, "dev-other", 4+24*60+1, "x")
	frozen := onlyGroup(t)
	require.True(t, frozen.IsFrozen)

	putTransfer(t, "tr-4", 6, "d", "e", 9500)
	putTransfer(t, "tr-5", 8, "e", "f", 9400)
	require.Equal(t, []storedGroup{frozen}, storedGroups(t))

	putTransfer(t, "tr-6", 10, "f", "g", 9300)

	groups := storedGroups(t)
	require.Len(t, groups, 2)
	require.Equal(t, frozen, groups[0])
	require.Equal(t, []string{"tr-4", "tr-5", "tr-6"}, groups[1].Events)
}

func TestGroups_ChainIgnoresRingTransfers(t *testing.T) {
	sc := loadScenario(t, "chain_and_ring")

	clearEventTables(t)
	playScenario(t, sc)

	onlyChain := func(groups []storedGroup) []storedGroup {
		return slices.DeleteFunc(groups, func(group storedGroup) bool {
			return group.Scheme != string(domain.GroupSchemeChain)
		})
	}

	require.Equal(t, onlyChain(expectedGroups(t, sc)), onlyChain(storedGroups(t)))
}

func TestGroups_ChainUpdatesFeaturesAndRisk(t *testing.T) {
	sc := loadScenario(t, "fast_chain")

	clearEventTables(t)

	var groupID string

	for _, raw := range sc.Events {
		event := decodeScenarioEvent(t, raw)
		playEvent(t, raw)

		switch event.EventID {
		case "evt-fc-with-0003":
			require.NoError(t, testPool.QueryRow(
				t.Context(),
				"SELECT id::text FROM groups WHERE scheme = 'chain'",
			).Scan(&groupID))

			var card handler.Group
			require.Equal(t, http.StatusOK, getJSON(t, groupsPath+"/"+groupID, &card))
			require.Equal(t, &domain.ChainFeatures{
				HopsCount:        3,
				PreservedPercent: 95,
			}, card.Features.Chain)
		case "evt-fc-with-0004":
			require.NotEmpty(t, groupID)

			var card handler.Group
			require.Equal(t, http.StatusOK, getJSON(t, groupsPath+"/"+groupID, &card))
			require.Equal(t, &domain.ChainFeatures{
				HopsCount:        4,
				PreservedPercent: 94,
			}, card.Features.Chain)
			require.Equal(t, 85, card.RiskScore)
		}
	}

	require.NotEmpty(t, groupID)
	require.Len(t, storedGroups(t), 1)
}

func requireAddressFeatures(t *testing.T, want string) {
	t.Helper()

	var features []byte
	require.NoError(t, testPool.QueryRow(t.Context(), "SELECT features FROM groups WHERE scheme = 'address'").Scan(&features))
	require.JSONEq(t, want, string(features))
}

func putCrowdLogins(t *testing.T, minute int, clients ...string) {
	t.Helper()

	for i, client := range clients {
		putLogins(t, "dev-"+client, minute+i, client)
	}
}

func putTransferToCollector(t *testing.T, minute int, client string) {
	t.Helper()

	transfer := handler.TransferPayload{
		OccurredAt:    eventTime.Add(time.Duration(minute) * time.Minute),
		FromAccountID: "acc-" + client,
		FromClientID:  "cli-" + client,
		ToAccountID:   "acc-collector",
		ToClientID:    "cli-organizer",
		Amount:        5000,
	}

	require.Equal(t, http.StatusCreated, putEvent(t, transfersPath+"transfer-"+client, transfer))
}

func TestGroups_FarmRiskCountsClientsOfWholeGroup(t *testing.T) {
	clearEventTables(t)

	putLogins(t, "dev-farm", 0, "a", "b", "c")
	putLogins(t, "dev-farm", 24*60+1, "d", "e")

	group := onlyGroup(t)
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-d", "acc-e"}, group.Members)
	require.Equal(t, farmRisk(60, "medium", 0, 10, 0), group.Risk)
}

func TestGroups_LateLoginAfterFreezeStaysOutOfGroup(t *testing.T) {
	clearEventTables(t)

	putLogins(t, "dev-farm", 3*60+27, "a", "b", "c")
	putLogins(t, "dev-other", 24*60+3*60+30, "x")
	putLogins(t, "dev-farm", 5*60, "d")

	group := onlyGroup(t)
	require.True(t, group.IsFrozen)
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c"}, group.Members)
}

func TestGroups_ParallelLoginsOnOneDeviceGiveOneGroup(t *testing.T) {
	clearEventTables(t)

	clients := []string{"a", "b", "c", "d", "e", "f"}
	statuses := make([]int, len(clients))

	var wg sync.WaitGroup

	for i, client := range clients {
		wg.Go(func() {
			statuses[i] = sendEvent(t.Context(), loginsPath+"login-"+client, deviceLogin("dev-farm", i, client))
		})
	}

	wg.Wait()

	for i, status := range statuses {
		require.Equal(t, http.StatusCreated, status, clients[i])
	}

	require.Equal(t, []string{"acc-a", "acc-b", "acc-c", "acc-d", "acc-e", "acc-f"}, onlyGroup(t).Members)
}

func TestGroups_FrozenGroupEventsDoNotCountForNewGroup(t *testing.T) {
	clearEventTables(t)

	putLogins(t, "dev-farm", 0, "a", "b", "c")

	_, err := testPool.Exec(t.Context(), "UPDATE groups SET is_frozen = TRUE")
	require.NoError(t, err)

	putLogins(t, "dev-farm", 3, "d", "e")
	require.Len(t, storedGroups(t), 1)

	putLogins(t, "dev-farm", 5, "f")

	groups := storedGroups(t)
	require.Len(t, groups, 2)
	require.Equal(t, []string{"acc-d", "acc-e", "acc-f"}, groups[1].Members)
	require.Equal(t, []string{"login-d", "login-e", "login-f"}, groups[1].Events)
}

func putLogins(t *testing.T, deviceID string, minute int, clients ...string) {
	t.Helper()

	for i, client := range clients {
		require.Equal(t, http.StatusCreated, putEvent(t, loginsPath+"login-"+client, deviceLogin(deviceID, minute+i, client)))
	}
}

func putTransfer(t *testing.T, id string, minute int, from, to string, amount int64) {
	t.Helper()

	transfer := handler.TransferPayload{
		OccurredAt:    eventTime.Add(time.Duration(minute) * time.Minute),
		FromAccountID: "acc-" + from,
		FromClientID:  "cli-" + from,
		ToAccountID:   "acc-" + to,
		ToClientID:    "cli-" + to,
		Amount:        amount,
	}

	require.Equal(t, http.StatusCreated, putEvent(t, transfersPath+id, transfer))
}

func deviceLogin(deviceID string, minute int, client string) handler.LoginPayload {
	return handler.LoginPayload{
		OccurredAt: eventTime.Add(time.Duration(minute) * time.Minute),
		AccountID:  "acc-" + client,
		ClientID:   "cli-" + client,
		DeviceID:   deviceID,
		AddressID:  "10.0.0.1",
	}
}

func onlyGroup(t *testing.T) storedGroup {
	t.Helper()

	groups := storedGroups(t)
	require.Len(t, groups, 1)

	return groups[0]
}

func loadScenario(t *testing.T, name string) scenario {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS(scenariosDir), name+".json")
	require.NoError(t, err)

	var sc scenario
	require.NoError(t, json.Unmarshal(data, &sc))

	return sc
}

func playScenario(t *testing.T, sc scenario) {
	t.Helper()

	for _, raw := range sc.Events {
		event := decodeScenarioEvent(t, raw)

		var (
			path string
			body any
		)

		switch event.Type {
		case "login":
			var login handler.LoginPayload
			require.NoError(t, json.Unmarshal(raw, &login))

			path, body = loginsPath+event.EventID, login
		case "transfer":
			var transfer handler.TransferPayload
			require.NoError(t, json.Unmarshal(raw, &transfer))

			path, body = transfersPath+event.EventID, transfer
		default:
			require.FailNow(t, fmt.Sprintf("unknown event type %q", event.Type))
		}

		require.Equal(t, http.StatusCreated, putEvent(t, path, body), event.EventID)
	}
}

func playEvent(t *testing.T, raw json.RawMessage) {
	t.Helper()

	event := decodeScenarioEvent(t, raw)

	var (
		path string
		body any
	)

	switch event.Type {
	case "login":
		var login handler.LoginPayload
		require.NoError(t, json.Unmarshal(raw, &login))

		path, body = loginsPath+event.EventID, login
	case "transfer":
		var transfer handler.TransferPayload
		require.NoError(t, json.Unmarshal(raw, &transfer))

		path, body = transfersPath+event.EventID, transfer
	default:
		require.FailNow(t, fmt.Sprintf("unknown event type %q", event.Type))
	}

	require.Equal(t, http.StatusCreated, putEvent(t, path, body), event.EventID)
}

func decodeScenarioEvent(t *testing.T, raw json.RawMessage) scenarioEvent {
	t.Helper()

	var event scenarioEvent
	require.NoError(t, json.Unmarshal(raw, &event))

	return event
}

func expectedGroups(t *testing.T, sc scenario) []storedGroup {
	t.Helper()

	events := make(map[string]scenarioEvent, len(sc.Events))

	for _, raw := range sc.Events {
		event := decodeScenarioEvent(t, raw)
		events[event.EventID] = event
	}

	groups := make([]storedGroup, 0, len(sc.Expected.Groups))

	for _, expected := range sc.Expected.Groups {
		group := storedGroup{
			Scheme:        expected.Scheme,
			Members:       slices.Sorted(slices.Values(expected.MemberAccountIDs)),
			Events:        slices.Sorted(slices.Values(expected.EventIDs)),
			AccountsCount: len(expected.MemberAccountIDs),
			Risk: storedRisk{
				Score: expected.RiskScore,
				Level: expected.RiskLevel,
				Parts: expected.RiskParts[expected.Scheme],
			},
		}

		for i, id := range group.Events {
			event, ok := events[id]
			require.True(t, ok, "expected event %s is not in scenario", id)

			if i == 0 || event.OccurredAt.Before(group.FirstEventAt) {
				group.FirstEventAt = event.OccurredAt
			}

			if event.OccurredAt.After(group.LastEventAt) {
				group.LastEventAt = event.OccurredAt
			}

			group.TotalAmount += event.Amount
		}

		groups = append(groups, group)
	}

	return groups
}

func storedGroups(t *testing.T) []storedGroup {
	t.Helper()

	rows, err := testPool.Query(t.Context(), `
		SELECT g.scheme,
		       ARRAY(SELECT account_id FROM group_members WHERE group_id = g.id ORDER BY account_id),
		       ARRAY(SELECT event_id FROM group_events WHERE group_id = g.id ORDER BY event_id),
		       g.first_event_at, g.last_event_at, g.accounts_count, g.total_amount, g.is_frozen,
			       g.risk_score, g.risk_level, g.risk_parts
		FROM groups g
		ORDER BY g.first_event_at, g.id`)
	require.NoError(t, err)

	defer rows.Close()

	groups := []storedGroup{}

	for rows.Next() {
		var g storedGroup

		err := rows.Scan(&g.Scheme, &g.Members, &g.Events, &g.FirstEventAt, &g.LastEventAt,
			&g.AccountsCount, &g.TotalAmount, &g.IsFrozen, &g.Risk.Score, &g.Risk.Level, &g.Risk.Parts)
		require.NoError(t, err)

		groups = append(groups, g)
	}

	require.NoError(t, rows.Err())

	return groups
}
