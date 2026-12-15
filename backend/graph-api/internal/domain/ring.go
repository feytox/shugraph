package domain

import (
	"cmp"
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

type RingRound []RingTransfer

type OpenRing struct {
	GroupID    uuid.UUID
	AccountIDs []string
	Rounds     []RingRound
}

type RingCandidate struct {
	accountIDs []string
	transfers  []RingTransfer
}

type Ring struct {
	AccountIDs   []string
	OpenGroupID  uuid.UUID
	HasOpenGroup bool
	NewRounds    []RingRound
	openRounds   []RingRound
}

func (r RingRules) Candidates(transfers []RingTransfer, link TransferLink) []RingCandidate {
	var candidates []RingCandidate

	byLink := indexByLink(transfers)
	for _, accountIDs := range r.accountSets(transfers, link) {
		candidates = append(candidates, RingCandidate{accountIDs: accountIDs, transfers: byLink.among(accountIDs)})
	}

	return candidates
}

func (r GroupRules) DetectRings(candidates []RingCandidate, openRings []OpenRing, eventID string, at time.Time) []Ring {
	var rings []Ring

	for _, candidate := range candidates {
		openRing, found := findOpenRing(openRings, candidate.accountIDs)

		newRounds := r.newRingRounds(candidate, openRing.Rounds, eventID, at)
		if len(newRounds) == 0 {
			continue
		}

		rings = append(rings, Ring{
			AccountIDs:   candidate.accountIDs,
			OpenGroupID:  openRing.GroupID,
			HasOpenGroup: found,
			NewRounds:    newRounds,
			openRounds:   openRing.Rounds,
		})
	}

	return rings
}

func (r GroupRules) newRingRounds(candidate RingCandidate, openRounds []RingRound, eventID string, at time.Time) []RingRound {
	search := newRoundSearch(r.Ring, candidate, openRounds)
	counted := slices.Clone(openRounds)
	searchFrom := at.Add(-r.Window)

	var added []RingRound

	for !searchFrom.After(at) {
		sequence := search.sequence(counted, searchFrom)
		if len(sequence) == 0 {
			break
		}

		windowStart := sequence[0].first().OccurredAt
		window := TimeWindow{Start: windowStart, End: windowStart.Add(r.Window)}
		inWindow := roundsWithin(sequence, window)

		if len(inWindow) >= r.Ring.MinRounds && roundsHave(inWindow, eventID) {
			found := search.unused(inWindow)
			search.use(found)

			added = append(added, found...)
			counted = append(counted, found...)
		}

		if !window.End.Before(search.lastAt) {
			break
		}

		searchFrom = windowStart.Add(time.Nanosecond)
	}

	return added
}

func (g Ring) Evidence() GroupEvidence {
	var eventIDs []string
	for _, round := range g.NewRounds {
		eventIDs = append(eventIDs, round.EventIDs()...)
	}

	slices.Sort(eventIDs)

	return GroupEvidence{EventIDs: eventIDs, AccountIDs: g.AccountIDs}
}

func (g Ring) Facts() RingFacts {
	var sent, returned int64

	rounds := slices.Concat(g.openRounds, g.NewRounds)
	for _, round := range rounds {
		sent += round.first().Amount
		returned += round.last().Amount
	}

	return RingFacts{
		RoundsCount:      len(rounds),
		AccountsCount:    len(g.AccountIDs),
		PreservedPercent: int(returned * percent / sent),
	}
}

func (r RingRound) EventIDs() []string {
	eventIDs := make([]string, 0, len(r))
	for _, transfer := range r {
		eventIDs = append(eventIDs, transfer.EventID)
	}

	return eventIDs
}

func (r RingRound) first() RingTransfer {
	return r[0]
}

func (r RingRound) last() RingTransfer {
	return r[len(r)-1]
}

func (r RingRound) has(eventID string) bool {
	return slices.ContainsFunc(r, func(transfer RingTransfer) bool { return transfer.EventID == eventID })
}

func roundsHave(rounds []RingRound, eventID string) bool {
	return slices.ContainsFunc(rounds, func(round RingRound) bool { return round.has(eventID) })
}

func roundsWithin(rounds []RingRound, window TimeWindow) []RingRound {
	var within []RingRound

	for _, round := range rounds {
		if window.Contains(round.first().OccurredAt) && window.Contains(round.last().OccurredAt) {
			within = append(within, round)
		}
	}

	return within
}

func compareRounds(a, b RingRound) int {
	return cmp.Or(
		a.first().OccurredAt.Compare(b.first().OccurredAt),
		a.last().OccurredAt.Compare(b.last().OccurredAt),
	)
}

func findOpenRing(rings []OpenRing, accountIDs []string) (OpenRing, bool) {
	index := slices.IndexFunc(rings, func(ring OpenRing) bool { return slices.Equal(ring.AccountIDs, accountIDs) })
	if index < 0 {
		return OpenRing{}, false
	}

	return rings[index], true
}

type accountPair struct {
	from string
	to   string
}

type ringTransfersByLink map[accountPair][]RingTransfer

func indexByLink(transfers []RingTransfer) ringTransfersByLink {
	index := make(ringTransfersByLink)

	for _, transfer := range transfers {
		pair := accountPair{from: transfer.FromAccountID, to: transfer.ToAccountID}
		index[pair] = append(index[pair], transfer)
	}

	return index
}

func (i ringTransfersByLink) among(accountIDs []string) []RingTransfer {
	var transfers []RingTransfer

	for _, from := range accountIDs {
		for _, to := range accountIDs {
			transfers = append(transfers, i[accountPair{from: from, to: to}]...)
		}
	}

	return transfers
}

func (r RingRules) accountSets(transfers []RingTransfer, link TransferLink) [][]string {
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
