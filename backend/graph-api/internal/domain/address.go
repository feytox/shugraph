package domain

import (
	"cmp"
	"maps"
	"slices"
	"time"
)

type AddressRules struct {
	MinClients          int
	MinDevices          int
	BurstWindow         time.Duration
	MinCollectorSenders int
}

type AddressLogin struct {
	EventID    string
	OccurredAt time.Time
	AccountID  string
	ClientID   string
	DeviceID   string
}

type AddressTransfer = TransferLink

type AddressGroup struct {
	Window       TimeWindow
	BurstMinutes int
	Logins       []AddressLogin
}

type clientFirstLogin struct {
	ClientID string
	FirstAt  time.Time
}

func (r GroupRules) DetectAddress(logins []AddressLogin, at time.Time) (AddressGroup, bool) {
	firstLogins := earliestClientLogins(logins)
	end := 0

	for start, first := range firstLogins {
		burstWindow := TimeWindow{Start: first.FirstAt, End: first.FirstAt.Add(r.Address.BurstWindow)}

		for ; end < len(firstLogins) && burstWindow.Contains(firstLogins[end].FirstAt); end++ {
		}

		groupWindow := TimeWindow{Start: first.FirstAt, End: first.FirstAt.Add(r.Window)}
		if !groupWindow.Contains(at) || end-start < r.Address.MinClients {
			continue
		}

		matched := collectClientLogins(logins, firstLogins[start:end], groupWindow)
		if uniqueDevicesCount(matched) < r.Address.MinDevices {
			continue
		}

		burstMinutes := wholeMinutesBetween(first.FirstAt, firstLogins[end-1].FirstAt)

		return AddressGroup{
			Window:       groupWindow,
			BurstMinutes: burstMinutes,
			Logins:       matched,
		}, true
	}

	return AddressGroup{}, false
}

func (g AddressGroup) AccountIDs() []string {
	return slices.Sorted(maps.Keys(g.members()))
}

func (r GroupRules) AddressEvidence(group AddressGroup, transfers []AddressTransfer) (GroupEvidence, bool) {
	members := group.members()
	collectors := collectorAccounts(members, transfers, r.Address.MinCollectorSenders)

	if len(collectors) == 0 {
		return GroupEvidence{}, false
	}

	events := make([]string, 0, len(group.Logins)+len(transfers))
	for _, login := range group.Logins {
		events = append(events, login.EventID)
	}

	for _, transfer := range transfers {
		if members.has(transfer.FromAccountID) && collectors.has(transfer.ToAccountID) {
			events = append(events, transfer.EventID)
		}
	}

	accounts := maps.Clone(members)
	maps.Copy(accounts, collectors)
	slices.Sort(events)

	return GroupEvidence{EventIDs: events, AccountIDs: slices.Sorted(maps.Keys(accounts))}, true
}

func (g AddressGroup) members() accountSet {
	members := make(accountSet, len(g.Logins))
	for _, login := range g.Logins {
		members[login.AccountID] = struct{}{}
	}

	return members
}

func earliestClientLogins(logins []AddressLogin) []clientFirstLogin {
	earliest := make(map[string]time.Time)
	for _, login := range logins {
		prev, ok := earliest[login.ClientID]
		if !ok || login.OccurredAt.Before(prev) {
			earliest[login.ClientID] = login.OccurredAt
		}
	}

	result := make([]clientFirstLogin, 0, len(earliest))
	for clientID, firstAt := range earliest {
		result = append(result, clientFirstLogin{ClientID: clientID, FirstAt: firstAt})
	}

	slices.SortFunc(result, func(a, b clientFirstLogin) int {
		return cmp.Or(a.FirstAt.Compare(b.FirstAt), cmp.Compare(a.ClientID, b.ClientID))
	})

	return result
}

func collectClientLogins(logins []AddressLogin, clients []clientFirstLogin, window TimeWindow) []AddressLogin {
	allowed := make(map[string]struct{}, len(clients))
	for _, client := range clients {
		allowed[client.ClientID] = struct{}{}
	}

	matched := make([]AddressLogin, 0, len(logins))
	for _, login := range logins {
		if _, ok := allowed[login.ClientID]; ok && window.Contains(login.OccurredAt) {
			matched = append(matched, login)
		}
	}

	slices.SortFunc(matched, func(a, b AddressLogin) int {
		return cmp.Or(a.OccurredAt.Compare(b.OccurredAt), cmp.Compare(a.EventID, b.EventID))
	})

	return matched
}

func uniqueDevicesCount(logins []AddressLogin) int {
	devices := make(map[string]struct{}, len(logins))
	for _, login := range logins {
		devices[login.DeviceID] = struct{}{}
	}

	return len(devices)
}
