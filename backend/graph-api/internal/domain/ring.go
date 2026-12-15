package domain

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
)

const percent = 100

type RingRules struct {
	MinAccounts         int
	MaxAccounts         int
	MinRounds           int
	MinPreservedPercent int
	MaxPreservedPercent int
}

type RingTransfer struct {
	TransferLink
	OccurredAt time.Time
	Amount     int64
}

type OpenRing struct {
	GroupID    uuid.UUID
	AccountIDs []string
	Transfers  []RingTransfer
}

type accountPair struct {
	from string
	to   string
}

type RingTransferIndex map[accountPair][]RingTransfer

type Ring struct {
	accountIDs []string
	rounds     []ringRound
}

type ringRound []RingTransfer

func FindOpenRing(rings []OpenRing, accountIDs []string) (OpenRing, bool) {
	index := slices.IndexFunc(rings, func(ring OpenRing) bool { return slices.Equal(ring.AccountIDs, accountIDs) })
	if index < 0 {
		return OpenRing{}, false
	}

	return rings[index], true
}

func NewRingTransferIndex(transfers []RingTransfer) RingTransferIndex {
	index := make(RingTransferIndex)

	for _, transfer := range transfers {
		pair := accountPair{from: transfer.FromAccountID, to: transfer.ToAccountID}
		index[pair] = append(index[pair], transfer)
	}

	return index
}

func (i RingTransferIndex) Among(accountIDs []string) []RingTransfer {
	var transfers []RingTransfer

	for _, from := range accountIDs {
		for _, to := range accountIDs {
			transfers = append(transfers, i[accountPair{from: from, to: to}]...)
		}
	}

	return transfers
}

func (r RingRules) AccountSets(transfers []RingTransfer, link TransferLink) [][]string {
	receivers := make(map[string]accountSet)
	for _, transfer := range transfers {
		if receivers[transfer.FromAccountID] == nil {
			receivers[transfer.FromAccountID] = make(accountSet)
		}

		receivers[transfer.FromAccountID][transfer.ToAccountID] = struct{}{}
	}

	var sets [][]string

	var walk func(path []string)

	walk = func(path []string) {
		for next := range receivers[path[len(path)-1]] {
			if next == link.FromAccountID && len(path) >= r.MinAccounts {
				sets = append(sets, slices.Sorted(slices.Values(path)))
			}

			if len(path) < r.MaxAccounts && !slices.Contains(path, next) {
				walk(append(path, next))
			}
		}
	}

	walk([]string{link.FromAccountID, link.ToAccountID})
	slices.SortFunc(sets, slices.Compare[[]string])

	return slices.CompactFunc(sets, slices.Equal[[]string])
}

func (r GroupRules) DetectRing(accountIDs []string, transfers, grouped []RingTransfer, eventID string) (Ring, bool) {
	ungrouped := ungroupedRingTransfers(transfers, grouped)

	ring, ok := r.ringWithEvent(accountIDs, slices.Concat(grouped, ungrouped), eventID)
	if ok && ring.includes(grouped) {
		return ring, true
	}

	if len(grouped) == 0 {
		return Ring{}, false
	}

	groupEnd := slices.MaxFunc(grouped, compareRingTransfers).OccurredAt
	later := slices.DeleteFunc(ungrouped, func(transfer RingTransfer) bool {
		return transfer.OccurredAt.Before(groupEnd)
	})

	ring, ok = r.ringWithEvent(accountIDs, slices.Concat(grouped, later), eventID)

	return ring, ok && ring.includes(grouped)
}

func (g Ring) Evidence() GroupEvidence {
	return GroupEvidence{EventIDs: slices.Sorted(maps.Keys(g.eventIDs())), AccountIDs: g.accountIDs}
}

func (g Ring) Facts() RingFacts {
	var sent, returned int64

	for _, round := range g.rounds {
		sent += round.first().Amount
		returned += round.last().Amount
	}

	return RingFacts{
		RoundsCount:      len(g.rounds),
		AccountsCount:    len(g.accountIDs),
		PreservedPercent: int(returned * percent / sent),
	}
}

func (g Ring) includes(transfers []RingTransfer) bool {
	eventIDs := g.eventIDs()

	return !slices.ContainsFunc(transfers, func(transfer RingTransfer) bool {
		_, ok := eventIDs[transfer.EventID]
		return !ok
	})
}

func (g Ring) eventIDs() map[string]struct{} {
	eventIDs := make(map[string]struct{})
	for _, transfer := range slices.Concat(g.rounds...) {
		eventIDs[transfer.EventID] = struct{}{}
	}

	return eventIDs
}

func (r ringRound) first() RingTransfer {
	return r[0]
}

func (r ringRound) last() RingTransfer {
	return r[len(r)-1]
}

func (r ringRound) has(eventID string) bool {
	return slices.ContainsFunc(r, func(transfer RingTransfer) bool { return transfer.EventID == eventID })
}

func (r GroupRules) ringWithEvent(accountIDs []string, transfers []RingTransfer, eventID string) (Ring, bool) {
	hasEvent := func(round ringRound) bool { return round.has(eventID) }

	for _, cluster := range r.roundClusters(r.Ring.sequentialRounds(accountIDs, transfers)) {
		if slices.ContainsFunc(cluster, hasEvent) {
			return Ring{accountIDs: accountIDs, rounds: cluster}, true
		}
	}

	return Ring{}, false
}

func (r GroupRules) roundClusters(rounds []ringRound) [][]ringRound {
	var clusters [][]ringRound

	clusterStart, clusterEnd := 0, 0

	for start := range len(rounds) - r.Ring.MinRounds + 1 {
		end := start + r.Ring.MinRounds
		if rounds[end-1].last().OccurredAt.Sub(rounds[start].first().OccurredAt) > r.Window {
			continue
		}

		if start >= clusterEnd {
			clusters = append(clusters, nil)
			clusterStart = start
		}

		clusterEnd = end
		clusters[len(clusters)-1] = rounds[clusterStart:clusterEnd]
	}

	return clusters
}

func (r RingRules) sequentialRounds(accountIDs []string, transfers []RingTransfer) []ringRound {
	remaining := slices.SortedFunc(slices.Values(transfers), compareRingTransfers)

	var rounds []ringRound

	for _, closing := range slices.Clone(remaining) {
		round, ok := r.findRound(accountIDs, remaining, closing)
		if !ok {
			continue
		}

		rounds = append(rounds, round)
		remaining = slices.DeleteFunc(remaining, func(transfer RingTransfer) bool {
			return transfer.OccurredAt.Before(closing.OccurredAt) || round.has(transfer.EventID)
		})
	}

	return rounds
}

func (r RingRules) findRound(accountIDs []string, transfers []RingTransfer, closing RingTransfer) (ringRound, bool) {
	search := roundSearch{
		rules:      r,
		accountIDs: accountIDs,
		closing:    closing,
		deadEnds:   make(map[roundStep]struct{}),
	}

	for _, transfer := range transfers {
		if !transfer.OccurredAt.After(closing.OccurredAt) {
			search.byEventID = append(search.byEventID, transfer)
		}
	}

	if !slices.ContainsFunc(search.byEventID, func(t RingTransfer) bool { return t.EventID == closing.EventID }) {
		return nil, false
	}

	slices.SortFunc(search.byEventID, func(a, b RingTransfer) int { return cmp.Compare(a.EventID, b.EventID) })

	for _, first := range search.byEventID {
		if first.FromAccountID != closing.ToAccountID || !r.preserves(first, closing) {
			continue
		}

		visited := search.accountBit(first.FromAccountID) | search.accountBit(first.ToAccountID)
		if round, ok := search.complete(ringRound{first}, visited); ok {
			return round, true
		}
	}

	return nil, false
}

type roundSearch struct {
	rules      RingRules
	accountIDs []string
	byEventID  []RingTransfer
	closing    RingTransfer
	deadEnds   map[roundStep]struct{}
}

type roundStep struct {
	eventID string
	visited uint
}

func (s roundSearch) complete(path ringRound, visited uint) (ringRound, bool) {
	step := roundStep{eventID: path.last().EventID, visited: visited}
	if _, ok := s.deadEnds[step]; ok {
		return nil, false
	}

	if len(path) == len(s.accountIDs)-1 {
		if s.rules.continues(path.last(), s.closing) {
			return append(path, s.closing), true
		}
	} else {
		for _, next := range s.byEventID {
			receiver := s.accountBit(next.ToAccountID)
			if visited&receiver != 0 || !s.rules.continues(path.last(), next) {
				continue
			}

			if round, ok := s.complete(append(path, next), visited|receiver); ok {
				return round, true
			}
		}
	}

	s.deadEnds[step] = struct{}{}

	return nil, false
}

func (s roundSearch) accountBit(accountID string) uint {
	return 1 << slices.Index(s.accountIDs, accountID)
}

func (r RingRules) continues(previous, next RingTransfer) bool {
	return previous.ToAccountID == next.FromAccountID &&
		!next.OccurredAt.Before(previous.OccurredAt) &&
		r.preserves(previous, next)
}

func (r RingRules) preserves(previous, next RingTransfer) bool {
	received := next.Amount * percent

	return received >= previous.Amount*int64(r.MinPreservedPercent) &&
		received <= previous.Amount*int64(r.MaxPreservedPercent)
}

func ungroupedRingTransfers(transfers, grouped []RingTransfer) []RingTransfer {
	groupedRound := ringRound(grouped)

	return slices.DeleteFunc(slices.Clone(transfers), func(transfer RingTransfer) bool {
		return groupedRound.has(transfer.EventID)
	})
}

func compareRingTransfers(a, b RingTransfer) int {
	return cmp.Or(a.OccurredAt.Compare(b.OccurredAt), cmp.Compare(a.EventID, b.EventID))
}
