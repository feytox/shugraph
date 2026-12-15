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

type AddressTransfer struct {
	TransferLink
	OccurredAt time.Time
}

type AddressGroup struct {
	Window TimeWindow
	Logins []AddressLogin
}

func (r GroupRules) DetectAddress(logins []AddressLogin, at time.Time) []AddressGroup {
	return r.addressCandidates(logins, nil, at)
}

func (r GroupRules) addressCandidates(logins []AddressLogin, transfers []AddressTransfer, at time.Time) []AddressGroup {
	sorted := sortedAddressLogins(logins)
	eventTimes := sortedEventTimes(logins, transfers)
	covered := make(map[string]struct{})
	coveredEnd, end := 0, 0

	var (
		groups        []AddressGroup
		coveredWindow TimeWindow
	)

	for start, first := range sorted {
		burstWindow := TimeWindow{Start: first.OccurredAt, End: first.OccurredAt.Add(r.Address.BurstWindow)}

		for ; end < len(sorted) && burstWindow.Contains(sorted[end].OccurredAt); end++ {
		}

		groupWindow := TimeWindow{Start: first.OccurredAt, End: first.OccurredAt.Add(r.Window)}
		if !groupWindow.Contains(at) {
			continue
		}

		if !hasClientOutside(sorted[max(start, coveredEnd):end], covered) &&
			!hasTimeBetween(eventTimes, coveredWindow.End, groupWindow.End) {
			continue
		}

		clients := uniqueClients(sorted[start:end])
		if len(clients) < r.Address.MinClients {
			continue
		}

		matched := collectClientLogins(sorted[start:], clients, groupWindow)
		if uniqueDevicesCount(matched) < r.Address.MinDevices {
			continue
		}

		groups = append(groups, AddressGroup{Window: groupWindow, Logins: matched})
		covered, coveredEnd, coveredWindow = clients, end, groupWindow
	}

	return groups
}

func AddressAccountIDs(groups []AddressGroup) []string {
	accounts := make(accountSet)
	for _, group := range groups {
		maps.Copy(accounts, group.members())
	}

	return slices.Sorted(maps.Keys(accounts))
}

func (r GroupRules) BestAddressEvidence(
	logins []AddressLogin,
	transfers []AddressTransfer,
	openGroupLogins []AddressLogin,
	at time.Time,
) (GroupEvidence, bool) {
	var (
		best      AddressGroup
		bestLinks collectorLinks
	)

	for _, candidate := range r.addressCandidates(logins, transfers, at) {
		if !r.Address.fitsOpenGroup(candidate, openGroupLogins) {
			continue
		}

		links := r.Address.collectorLinks(candidate, transfers)
		if len(links.collectors) == 0 {
			continue
		}

		order := cmp.Or(
			cmp.Compare(len(links.senders), len(bestLinks.senders)),
			cmp.Compare(len(uniqueClients(candidate.Logins)), len(uniqueClients(best.Logins))),
			candidate.Window.Start.Compare(best.Window.Start),
		)
		if order > 0 {
			best, bestLinks = candidate, links
		}
	}

	if len(bestLinks.collectors) == 0 {
		return GroupEvidence{}, false
	}

	return best.evidence(bestLinks), true
}

func (r AddressRules) fitsOpenGroup(candidate AddressGroup, openGroupLogins []AddressLogin) bool {
	if len(openGroupLogins) == 0 {
		return true
	}

	firstLogins := slices.Collect(maps.Values(firstLoginByClient(slices.Concat(openGroupLogins, candidate.Logins))))
	earliest := slices.MinFunc(firstLogins, time.Time.Compare)
	latest := slices.MaxFunc(firstLogins, time.Time.Compare)

	return latest.Sub(earliest) <= r.BurstWindow
}

type collectorLinks struct {
	collectors accountSet
	senders    accountSet
	eventIDs   []string
}

func (r AddressRules) collectorLinks(group AddressGroup, transfers []AddressTransfer) collectorLinks {
	members := group.members()

	inWindow := make([]TransferLink, 0, len(transfers))
	for _, transfer := range transfers {
		if group.Window.Contains(transfer.OccurredAt) {
			inWindow = append(inWindow, transfer.TransferLink)
		}
	}

	links := collectorLinks{
		collectors: collectorAccounts(members, inWindow, r.MinCollectorSenders),
		senders:    make(accountSet),
	}

	for _, transfer := range inWindow {
		if members.has(transfer.FromAccountID) && links.collectors.has(transfer.ToAccountID) {
			links.senders[transfer.FromAccountID] = struct{}{}
			links.eventIDs = append(links.eventIDs, transfer.EventID)
		}
	}

	return links
}

func (g AddressGroup) evidence(links collectorLinks) GroupEvidence {
	events := slices.Clone(links.eventIDs)
	for _, login := range g.Logins {
		events = append(events, login.EventID)
	}

	accounts := g.members()
	maps.Copy(accounts, links.collectors)
	slices.Sort(events)

	return GroupEvidence{EventIDs: events, AccountIDs: slices.Sorted(maps.Keys(accounts))}
}

func (g AddressGroup) members() accountSet {
	members := make(accountSet, len(g.Logins))
	for _, login := range g.Logins {
		members[login.AccountID] = struct{}{}
	}

	return members
}

func sortedAddressLogins(logins []AddressLogin) []AddressLogin {
	return slices.SortedFunc(slices.Values(logins), func(a, b AddressLogin) int {
		return cmp.Or(a.OccurredAt.Compare(b.OccurredAt), cmp.Compare(a.EventID, b.EventID))
	})
}

func sortedEventTimes(logins []AddressLogin, transfers []AddressTransfer) []time.Time {
	times := make([]time.Time, 0, len(logins)+len(transfers))
	for _, login := range logins {
		times = append(times, login.OccurredAt)
	}

	for _, transfer := range transfers {
		times = append(times, transfer.OccurredAt)
	}

	slices.SortFunc(times, time.Time.Compare)

	return times
}

func hasTimeBetween(sorted []time.Time, after, until time.Time) bool {
	next, _ := slices.BinarySearchFunc(sorted, after, func(at, target time.Time) int {
		if at.After(target) {
			return 1
		}

		return -1
	})

	return next < len(sorted) && !sorted[next].After(until)
}

func firstLoginByClient(logins []AddressLogin) map[string]time.Time {
	first := make(map[string]time.Time)
	for _, login := range logins {
		prev, ok := first[login.ClientID]
		if !ok || login.OccurredAt.Before(prev) {
			first[login.ClientID] = login.OccurredAt
		}
	}

	return first
}

func uniqueClients(logins []AddressLogin) map[string]struct{} {
	clients := make(map[string]struct{})
	for _, login := range logins {
		clients[login.ClientID] = struct{}{}
	}

	return clients
}

func hasClientOutside(logins []AddressLogin, clients map[string]struct{}) bool {
	return slices.ContainsFunc(logins, func(login AddressLogin) bool {
		_, ok := clients[login.ClientID]
		return !ok
	})
}

func collectClientLogins(logins []AddressLogin, clients map[string]struct{}, window TimeWindow) []AddressLogin {
	matched := make([]AddressLogin, 0, len(clients))
	for _, login := range logins {
		if _, ok := clients[login.ClientID]; ok && window.Contains(login.OccurredAt) {
			matched = append(matched, login)
		}
	}

	return matched
}

func uniqueDevicesCount(logins []AddressLogin) int {
	devices := make(map[string]struct{}, len(logins))
	for _, login := range logins {
		devices[login.DeviceID] = struct{}{}
	}

	return len(devices)
}
