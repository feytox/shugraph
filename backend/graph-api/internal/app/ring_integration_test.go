//go:build integration

package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

func TestGroups_RingNextToChain(t *testing.T) {
	sc := loadScenario(t, "chain_and_ring")

	clearEventTables(t)
	playScenario(t, sc)

	onlyRing := func(groups []storedGroup) []storedGroup {
		return slices.DeleteFunc(groups, func(group storedGroup) bool {
			return group.Scheme != string(domain.GroupSchemeRing)
		})
	}

	require.Equal(t, onlyRing(expectedGroups(t, sc)), onlyRing(storedGroups(t)))
	requireRingFeatures(t, 2, 96)
}

func TestGroups_RingInReverseOrderGivesSameGroup(t *testing.T) {
	sc := loadScenario(t, "ring")
	slices.Reverse(sc.Events)

	clearEventTables(t)
	playScenario(t, sc)

	require.Equal(t, expectedGroups(t, sc), storedGroups(t))
	requireRingFeatures(t, 2, 97)
}

func TestGroups_RingGrowsUntilFrozen(t *testing.T) {
	clearEventTables(t)

	putRound(t, 1, 0)
	require.Empty(t, storedGroups(t))

	putRound(t, 2, 10)
	require.Equal(t, ringRisk(95, 15, 0), onlyGroup(t).Risk)
	requireRingFeatures(t, 2, 100)

	putRound(t, 3, 35)

	group := onlyGroup(t)
	require.Equal(t, []string{"acc-a", "acc-b", "acc-c"}, group.Members)
	require.Len(t, group.Events, 9)
	require.Equal(t, ringRisk(100, 10, 10), group.Risk)
	requireRingFeatures(t, 3, 100)

	putLogins(t, "dev-other", 37+24*60+1, "x")

	frozen := onlyGroup(t)
	require.True(t, frozen.IsFrozen)

	putRound(t, 4, 60)
	require.Equal(t, frozen, onlyGroup(t))

	putRound(t, 5, 70)

	groups := storedGroups(t)
	require.Len(t, groups, 2)
	require.Equal(t, frozen, groups[0])
	require.Equal(t, []string{
		"round-4-0", "round-4-1", "round-4-2", "round-5-0", "round-5-1", "round-5-2",
	}, groups[1].Events)
}

func TestGroups_RingsWithDifferentAccountsAreSeparate(t *testing.T) {
	clearEventTables(t)

	putRound(t, 1, 0)
	putRound(t, 2, 10)

	for round := range 2 {
		for hop, link := range [][2]string{{"a", "b"}, {"b", "c"}, {"c", "d"}, {"d", "a"}} {
			putTransfer(t, fmt.Sprintf("wide-%d-%d", round, hop), time.Duration(20+round*10+hop)*time.Minute, link[0], link[1], 10000)
		}
	}

	var members [][]string

	for _, group := range storedGroups(t) {
		if group.Scheme != string(domain.GroupSchemeRing) {
			continue
		}

		members = append(members, group.Members)
	}

	require.ElementsMatch(t, [][]string{
		{"acc-a", "acc-b", "acc-c"},
		{"acc-a", "acc-b", "acc-c", "acc-d"},
	}, members)
}

func TestGroups_RingKeepsRoundsAfterLateTransfer(t *testing.T) {
	clearEventTables(t)

	putRound(t, 1, 0)
	putRound(t, 2, 10)

	opened := onlyGroup(t)

	putTransfer(t, "late", time.Minute, "c", "a", 10000)
	require.Equal(t, opened, onlyGroup(t))

	putRound(t, 3, 20)
	require.Subset(t, onlyGroup(t).Events, opened.Events)
	require.Len(t, onlyGroup(t).Events, 9)
}

func TestGroups_RingKeepsCountedRoundTransfersInPlace(t *testing.T) {
	clearEventTables(t)

	putRound(t, 1, 0)
	putRound(t, 2, 10)

	putTransfer(t, "a-return", 12*time.Minute, "c", "a", 9000)
	putTransfer(t, "third-1", 13*time.Minute, "a", "b", 9500)
	putTransfer(t, "third-2", 14*time.Minute, "b", "c", 9500)

	require.Len(t, onlyGroup(t).Events, 9)
	require.Equal(t, 100, onlyGroup(t).Risk.Score)
	requireRingFeatures(t, 3, 101)

	putRound(t, 4, 20)
	require.Len(t, onlyGroup(t).Events, 12)
	requireRingFeatures(t, 4, 101)
}

func TestGroups_RingAddsRoundsOfNextWindow(t *testing.T) {
	clearEventTables(t)

	putRound(t, 1, 0)
	putTransfer(t, "slow-0", 10*time.Minute, "a", "b", 10000)
	putTransfer(t, "slow-1", 20*time.Minute, "b", "c", 10000)
	putTransfer(t, "slow-2", 27*time.Minute, "c", "a", 10000)
	require.Len(t, onlyGroup(t).Events, 6)

	putRound(t, 3, 24*60+11)
	require.Len(t, onlyGroup(t).Events, 6)

	putRound(t, 4, 24*60+14)
	require.Len(t, onlyGroup(t).Events, 12)
	requireRingFeatures(t, 4, 100)
}

func TestGroups_RingIgnoresEarlyTransferOutsideWindow(t *testing.T) {
	clearEventTables(t)

	putTransfer(t, "early", time.Minute, "a", "b", 10000)
	putRound(t, 1, 3)
	putTransfer(t, "round-2-0", 24*60*time.Minute, "a", "b", 10000)
	putTransfer(t, "round-2-2", (24*60+2)*time.Minute, "c", "a", 10000)
	require.Empty(t, storedGroups(t))

	putTransfer(t, "round-2-1", (24*60+1)*time.Minute, "b", "c", 10000)
	require.Equal(t, []string{
		"round-1-0", "round-1-1", "round-1-2", "round-2-0", "round-2-1", "round-2-2",
	}, onlyGroup(t).Events)
}

func TestGroups_RingAddsLateRoundWithinWindowOfCountedOnes(t *testing.T) {
	clearEventTables(t)

	putRound(t, 1, 24*60)
	putRound(t, 2, 24*60+10)
	require.Len(t, onlyGroup(t).Events, 6)

	putTransfer(t, "early", time.Minute, "a", "b", 10000)
	putRound(t, 3, 3)

	group := onlyGroup(t)
	require.Equal(t, []string{
		"round-1-0", "round-1-1", "round-1-2",
		"round-2-0", "round-2-1", "round-2-2",
		"round-3-0", "round-3-1", "round-3-2",
	}, group.Events)
	require.Equal(t, 90, group.Risk.Score)
	requireRingFeatures(t, 3, 100)
}

func ringRisk(score, speed, rounds int) storedRisk {
	return storedRisk{
		Score: score,
		Level: "high",
		Parts: map[string]int{"scheme": 65, "speed": speed, "rounds": rounds, "accounts": 0, "preserved": 15},
	}
}

func requireRingFeatures(t *testing.T, rounds, preservedPercent int) {
	t.Helper()

	var features []byte
	require.NoError(t, testPool.QueryRow(t.Context(), "SELECT features FROM groups WHERE scheme = 'ring'").Scan(&features))
	require.JSONEq(t, fmt.Sprintf(`{"ring":{"rounds_count":%d,"preserved_percent":%d}}`, rounds, preservedPercent), string(features))
}

func putRound(t *testing.T, number, minute int) {
	t.Helper()

	for hop, link := range [][2]string{{"a", "b"}, {"b", "c"}, {"c", "a"}} {
		putTransfer(t, fmt.Sprintf("round-%d-%d", number, hop), time.Duration(minute+hop)*time.Minute, link[0], link[1], 10000)
	}
}
