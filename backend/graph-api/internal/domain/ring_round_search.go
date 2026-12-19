package domain

import (
	"cmp"
	"maps"
	"slices"
	"time"
)

type roundSearch struct {
	rules      RingRules
	accountIDs []string
	byTime     []RingTransfer
	bySender   map[string][]RingTransfer
	openings   map[string][]RingTransfer
	used       map[string]struct{}
	lastAt     time.Time
}

func newRoundSearch(rules RingRules, candidate RingCandidate, openRounds []RingRound) roundSearch {
	search := roundSearch{
		rules:      rules,
		accountIDs: candidate.accountIDs,
		bySender:   make(map[string][]RingTransfer),
		openings:   make(map[string][]RingTransfer),
		used:       make(map[string]struct{}),
	}
	search.use(openRounds)

	for _, transfer := range candidate.transfers {
		if !search.isUsed(transfer) {
			search.byTime = append(search.byTime, transfer)
		}
	}

	byEventID := slices.SortedFunc(slices.Values(search.byTime), func(a, b RingTransfer) int {
		return cmp.Compare(a.EventID, b.EventID)
	})
	for _, transfer := range byEventID {
		search.bySender[transfer.FromAccountID] = append(search.bySender[transfer.FromAccountID], transfer)
	}

	search.indexOpenings(byEventID)

	slices.SortFunc(search.byTime, func(a, b RingTransfer) int {
		return cmp.Or(a.OccurredAt.Compare(b.OccurredAt), cmp.Compare(a.EventID, b.EventID))
	})

	if len(search.byTime) > 0 {
		search.lastAt = search.byTime[len(search.byTime)-1].OccurredAt
	}

	for _, round := range openRounds {
		if round.last().OccurredAt.After(search.lastAt) {
			search.lastAt = round.last().OccurredAt
		}
	}

	return search
}

func (s roundSearch) indexOpenings(byEventID []RingTransfer) {
	deadEnds := make(map[roundStep]struct{})

	for _, transfer := range byEventID {
		if s.reachesLastAccount(transfer, s.startedWith(transfer), deadEnds) {
			s.openings[transfer.FromAccountID] = append(s.openings[transfer.FromAccountID], transfer)
		}
	}
}

func (s roundSearch) reachesLastAccount(last RingTransfer, visited accountBits, deadEnds map[roundStep]struct{}) bool {
	if visited == s.allAccounts() {
		return true
	}

	step := roundStep{eventID: last.EventID, visited: visited}
	if _, ok := deadEnds[step]; ok {
		return false
	}

	for _, next := range s.bySender[last.ToAccountID] {
		receiver := s.accountBit(next.ToAccountID)
		if visited&receiver == 0 && s.rules.continues(last, next) && s.reachesLastAccount(next, visited|receiver, deadEnds) {
			return true
		}
	}

	deadEnds[step] = struct{}{}

	return false
}

func (s roundSearch) use(rounds []RingRound) {
	for _, round := range rounds {
		for _, transfer := range round {
			s.used[transfer.EventID] = struct{}{}
		}
	}
}

func (s roundSearch) isUsed(transfer RingTransfer) bool {
	_, ok := s.used[transfer.EventID]
	return ok
}

func (s roundSearch) unused(rounds []RingRound) []RingRound {
	var unused []RingRound

	for _, round := range rounds {
		if !s.isUsed(round.first()) {
			unused = append(unused, round)
		}
	}

	return unused
}

func (s roundSearch) sequence(counted []RingRound, from time.Time) []RingRound {
	s.used = maps.Clone(s.used)

	var sequence []RingRound

	for _, round := range slices.SortedStableFunc(slices.Values(counted), compareRounds) {
		if !round.first().OccurredAt.Before(from) {
			sequence = append(sequence, s.roundsBetween(TimeWindow{Start: from, End: round.first().OccurredAt})...)
			sequence = append(sequence, round)
		}

		if round.last().OccurredAt.After(from) {
			from = round.last().OccurredAt
		}
	}

	return append(sequence, s.roundsBetween(TimeWindow{Start: from, End: s.lastAt})...)
}

func (s roundSearch) roundsBetween(gap TimeWindow) []RingRound {
	start, _ := slices.BinarySearchFunc(s.byTime, gap.Start, func(transfer RingTransfer, at time.Time) int {
		return transfer.OccurredAt.Compare(at)
	})

	var rounds []RingRound

	for _, closing := range s.byTime[start:] {
		if closing.OccurredAt.After(gap.End) {
			break
		}

		round, ok := s.findRound(closing, gap.Start)
		if !ok {
			continue
		}

		s.use([]RingRound{round})

		rounds = append(rounds, round)
		gap.Start = closing.OccurredAt
	}

	return rounds
}

func (s roundSearch) findRound(closing RingTransfer, from time.Time) (RingRound, bool) {
	if s.isUsed(closing) {
		return nil, false
	}

	path := roundPath{
		roundSearch: s,
		closing:     closing,
		window:      TimeWindow{Start: from, End: closing.OccurredAt},
		deadEnds:    make(map[roundStep]struct{}),
	}

	for _, first := range s.openings[closing.ToAccountID] {
		if !path.allows(first) || !s.rules.preserves(first, closing) {
			continue
		}

		if round, ok := path.complete(RingRound{first}, s.startedWith(first)); ok {
			return round, true
		}
	}

	return nil, false
}

type accountBits uint

func (s roundSearch) accountBit(accountID string) accountBits {
	return 1 << slices.Index(s.accountIDs, accountID)
}

func (s roundSearch) startedWith(first RingTransfer) accountBits {
	return s.accountBit(first.FromAccountID) | s.accountBit(first.ToAccountID)
}

func (s roundSearch) allAccounts() accountBits {
	return 1<<len(s.accountIDs) - 1
}

type roundStep struct {
	eventID string
	visited accountBits
}

type roundPath struct {
	roundSearch
	closing  RingTransfer
	window   TimeWindow
	deadEnds map[roundStep]struct{}
}

func (p roundPath) allows(transfer RingTransfer) bool {
	return p.window.Contains(transfer.OccurredAt) && !p.isUsed(transfer)
}

func (p roundPath) complete(round RingRound, visited accountBits) (RingRound, bool) {
	if visited == p.allAccounts() {
		return append(round, p.closing), p.rules.continues(round.last(), p.closing)
	}

	step := roundStep{eventID: round.last().EventID, visited: visited}
	if _, ok := p.deadEnds[step]; ok {
		return nil, false
	}

	for _, next := range p.bySender[round.last().ToAccountID] {
		receiver := p.accountBit(next.ToAccountID)
		if visited&receiver != 0 || !p.allows(next) || !p.rules.continues(round.last(), next) {
			continue
		}

		if completed, ok := p.complete(append(round, next), visited|receiver); ok {
			return completed, true
		}
	}

	p.deadEnds[step] = struct{}{}

	return nil, false
}
