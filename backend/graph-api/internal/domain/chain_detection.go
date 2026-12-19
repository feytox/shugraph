package domain

import (
	"cmp"
	"math"
	"slices"
	"time"
)

type ChainRules struct {
	MinTransferCount    int
	MinPreservedPercent int
	MaxPreservedPercent int
	TimeWindow          time.Duration
}

type AmountRange struct {
	Min int64
	Max int64
}

func (r AmountRange) Contains(amount int64) bool {
	return amount >= r.Min && amount <= r.Max
}

type ChainTransferQuery struct {
	AccountID string
	Window    TimeWindow
	Amount    AmountRange
}

type ChainNeighborFunc func(query ChainTransferQuery) ([]ChainTransfer, error)

func (r GroupRules) DetectChains(anchor ChainTransfer, prev, next ChainNeighborFunc) ([]Chain, error) {
	leftBranches, err := r.Chain.findBranches(anchor, backwardChainDirection, prev)
	if err != nil {
		return nil, err
	}

	rightBranches, err := r.Chain.findBranches(anchor, forwardChainDirection, next)
	if err != nil {
		return nil, err
	}

	var candidates []Chain

	for _, left := range leftBranches {
		for _, right := range rightBranches {
			full := combineChainBranches(left, anchor, right)
			candidates = append(candidates, r.Chain.trimValidChains(full, len(left))...)
		}
	}

	return maximalChains(candidates), nil
}

type chainDirection struct {
	buildQuery  func(r ChainRules, anchor, cur ChainTransfer) ChainTransferQuery
	nextAccount func(t ChainTransfer) string
}

var backwardChainDirection = chainDirection{
	buildQuery: func(r ChainRules, anchor, cur ChainTransfer) ChainTransferQuery {
		return ChainTransferQuery{
			AccountID: cur.FromID,
			Window: TimeWindow{
				Start: anchor.OccurredAt.Add(-r.TimeWindow),
				End:   cur.OccurredAt,
			},
			Amount: r.backwardAmountRange(cur.Amount),
		}
	},
	nextAccount: func(t ChainTransfer) string {
		return t.FromID
	},
}

var forwardChainDirection = chainDirection{
	buildQuery: func(r ChainRules, anchor, cur ChainTransfer) ChainTransferQuery {
		return ChainTransferQuery{
			AccountID: cur.ToID,
			Window: TimeWindow{
				Start: cur.OccurredAt,
				End:   anchor.OccurredAt.Add(r.TimeWindow),
			},
			Amount: r.forwardAmountRange(cur.Amount),
		}
	},
	nextAccount: func(t ChainTransfer) string {
		return t.ToID
	},
}

func (r ChainRules) forwardAmountRange(amount int64) AmountRange {
	if amount <= 0 {
		return AmountRange{Min: 1, Max: 0}
	}

	minAmount := int64(0)
	if r.MinPreservedPercent > 0 {
		minAmount = ceilDiv(amount*int64(r.MinPreservedPercent), 100)
	}

	maxAmount := int64(math.MaxInt64)
	if r.MaxPreservedPercent > 0 {
		maxAmount = amount * int64(r.MaxPreservedPercent) / 100
	}

	return AmountRange{Min: minAmount, Max: maxAmount}
}

func (r ChainRules) backwardAmountRange(amount int64) AmountRange {
	if amount <= 0 {
		return AmountRange{Min: 1, Max: 0}
	}

	minAmount := int64(0)
	if r.MaxPreservedPercent > 0 {
		minAmount = ceilDiv(amount*100, int64(r.MaxPreservedPercent))
	}

	maxAmount := int64(math.MaxInt64)
	if r.MinPreservedPercent > 0 {
		maxAmount = amount * 100 / int64(r.MinPreservedPercent)
	}

	return AmountRange{Min: minAmount, Max: maxAmount}
}

func (r ChainRules) findBranches(
	anchor ChainTransfer,
	dir chainDirection,
	fetch ChainNeighborFunc,
) ([][]ChainTransfer, error) {
	visited := accountSet{
		anchor.FromID: {},
		anchor.ToID:   {},
	}

	var branches [][]ChainTransfer

	var path []ChainTransfer

	var dfs func(cur ChainTransfer) error

	dfs = func(cur ChainTransfer) error {
		query := dir.buildQuery(r, anchor, cur)

		neighbors, err := fetch(query)
		if err != nil {
			return err
		}

		extended := false

		for _, n := range neighbors {
			acc := dir.nextAccount(n)
			if visited.has(acc) {
				continue
			}

			extended = true
			visited[acc] = struct{}{}

			path = append(path, n)

			if err := dfs(n); err != nil {
				return err
			}

			path = path[:len(path)-1]

			delete(visited, acc)
		}

		if !extended {
			branches = append(branches, slices.Clone(path))
		}

		return nil
	}

	if err := dfs(anchor); err != nil {
		return nil, err
	}

	return branches, nil
}

func ceilDiv(numerator, denominator int64) int64 {
	if numerator <= 0 {
		return 0
	}

	return (numerator + denominator - 1) / denominator
}

func (r ChainRules) trimValidChains(full []ChainTransfer, anchorIdx int) []Chain {
	if len(full) < r.MinTransferCount {
		return nil
	}

	maxEnds := overlapLimits(full, anchorIdx)

	var result []Chain

	bestEnd := anchorIdx - 1

	for start := 0; start <= anchorIdx; start++ {
		if maxEnds[start]-start+1 < r.MinTransferCount {
			continue
		}

		for end := maxEnds[start]; end > bestEnd && end-start+1 >= r.MinTransferCount; end-- {
			if !r.isValidEndpoints(full[start], full[end]) {
				continue
			}

			result = append(result, Chain{Transfers: slices.Clone(full[start : end+1])})
			bestEnd = end

			break
		}

		if bestEnd == len(full)-1 {
			break
		}
	}

	return result
}

func overlapLimits(full []ChainTransfer, anchorIdx int) []int {
	limits := make([]int, anchorIdx+1)
	lastIdx := len(full) - 1

	if anchorIdx == 0 || anchorIdx == lastIdx {
		for i := range limits {
			limits[i] = lastIdx
		}

		return limits
	}

	rightPos := make(map[string]int, lastIdx-anchorIdx)
	for j := anchorIdx + 1; j <= lastIdx; j++ {
		rightPos[full[j].ToID] = j
	}

	limit := lastIdx
	limits[anchorIdx] = limit

	for i := anchorIdx - 1; i >= 0; i-- {
		if conflictIdx, ok := rightPos[full[i].FromID]; ok && conflictIdx-1 < limit {
			limit = conflictIdx - 1
		}

		limits[i] = limit
	}

	return limits
}

func (r ChainRules) isValidEndpoints(first, last ChainTransfer) bool {
	span := last.OccurredAt.Sub(first.OccurredAt)
	if span < 0 || span > r.TimeWindow {
		return false
	}

	if first.Amount <= 0 || last.Amount <= 0 {
		return false
	}

	if r.MinPreservedPercent > 0 && last.Amount*100 < first.Amount*int64(r.MinPreservedPercent) {
		return false
	}

	if r.MaxPreservedPercent > 0 && last.Amount*100 > first.Amount*int64(r.MaxPreservedPercent) {
		return false
	}

	return true
}

func combineChainBranches(left []ChainTransfer, anchor ChainTransfer, right []ChainTransfer) []ChainTransfer {
	transfers := make([]ChainTransfer, 0, len(left)+1+len(right))

	for _, l := range slices.Backward(left) {
		transfers = append(transfers, l)
	}

	transfers = append(transfers, anchor)
	transfers = append(transfers, right...)

	return transfers
}

func maximalChains(chains []Chain) []Chain {
	if len(chains) <= 1 {
		return chains
	}

	sorted := slices.Clone(chains)
	slices.SortFunc(sorted, compareChains)

	result := make([]Chain, 0, len(sorted))

	for _, candidate := range sorted {
		if slices.ContainsFunc(result, func(kept Chain) bool {
			return isSubchain(candidate, kept)
		}) {
			continue
		}

		result = append(result, candidate)
	}

	return result
}

func compareChains(a, b Chain) int {
	if n := cmp.Compare(len(b.Transfers), len(a.Transfers)); n != 0 {
		return n
	}

	for i := range a.Transfers {
		if n := cmp.Compare(a.Transfers[i].EventID, b.Transfers[i].EventID); n != 0 {
			return n
		}
	}

	return 0
}

func isSubchain(sub, full Chain) bool {
	if len(sub.Transfers) > len(full.Transfers) {
		return false
	}

	limit := len(full.Transfers) - len(sub.Transfers)
	for offset := 0; offset <= limit; offset++ {
		if matchesAtOffset(sub.Transfers, full.Transfers[offset:]) {
			return true
		}
	}

	return false
}

func matchesAtOffset(sub, target []ChainTransfer) bool {
	for i := range sub {
		if sub[i].EventID != target[i].EventID {
			return false
		}
	}

	return true
}
