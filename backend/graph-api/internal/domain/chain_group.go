package domain

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
)

type OpenChainGroup struct {
	ID         uuid.UUID
	DetectedAt time.Time
	EventIDs   []string
}

type OpenChainGroups []OpenChainGroup

type ChainExtension struct {
	GroupID uuid.UUID
	Chain   Chain
}

type ChainGroupPlan struct {
	Extend []ChainExtension
	Create []Chain
}

func ChainEventIDs(chains []Chain) []string {
	events := make(map[string]struct{})

	for _, chain := range chains {
		for _, transfer := range chain.Transfers {
			events[transfer.EventID] = struct{}{}
		}
	}

	return slices.Sorted(maps.Keys(events))
}

type matchedChainGroup struct {
	group OpenChainGroup
	start int
	end   int
}

type chainCandidate struct {
	chain     Chain
	anchorIdx int
	upper     *matchedChainGroup
	suffix    *matchedChainGroup
}

type chainGroupBuckets struct {
	order   []uuid.UUID
	byGroup map[uuid.UUID][]chainCandidate
}

func newChainGroupBuckets() chainGroupBuckets {
	return chainGroupBuckets{
		byGroup: make(map[uuid.UUID][]chainCandidate),
	}
}

func (b *chainGroupBuckets) add(groupID uuid.UUID, cand chainCandidate) {
	if len(b.byGroup[groupID]) == 0 {
		b.order = append(b.order, groupID)
	}

	b.byGroup[groupID] = append(b.byGroup[groupID], cand)
}

func (b *chainGroupBuckets) resolve(isUpper bool, extended map[uuid.UUID]struct{}, plan *ChainGroupPlan) {
	for _, groupID := range b.order {
		candidates := b.byGroup[groupID]
		if _, exists := extended[groupID]; exists {
			for _, cand := range candidates {
				plan.Create = append(plan.Create, cand.chain)
			}

			continue
		}

		winnerIdx := pickBestChainExtension(candidates, isUpper)

		extended[groupID] = struct{}{}
		plan.Extend = append(plan.Extend, ChainExtension{
			GroupID: groupID,
			Chain:   candidates[winnerIdx].chain,
		})

		for i, cand := range candidates {
			if i != winnerIdx {
				plan.Create = append(plan.Create, cand.chain)
			}
		}
	}
}

func (g OpenChainGroups) Plan(anchorEventID string, chains []Chain) ChainGroupPlan {
	if len(chains) == 0 {
		return ChainGroupPlan{}
	}

	if len(g) == 0 {
		return ChainGroupPlan{Create: slices.Clone(chains)}
	}

	var plan ChainGroupPlan

	uppers := newChainGroupBuckets()
	suffixes := newChainGroupBuckets()

	for _, chain := range chains {
		cand := g.classify(anchorEventID, chain)
		if cand.upper != nil {
			uppers.add(cand.upper.group.ID, cand)
			continue
		}

		if cand.suffix != nil {
			suffixes.add(cand.suffix.group.ID, cand)
			continue
		}

		plan.Create = append(plan.Create, chain)
	}

	extended := make(map[uuid.UUID]struct{}, len(uppers.order)+len(suffixes.order))
	uppers.resolve(true, extended, &plan)
	suffixes.resolve(false, extended, &plan)

	return plan
}

func (g OpenChainGroups) classify(anchorEventID string, chain Chain) chainCandidate {
	idxByEvent := make(map[string]int, len(chain.Transfers))
	anchorIdx := -1

	for i, transfer := range chain.Transfers {
		idxByEvent[transfer.EventID] = i
		if transfer.EventID == anchorEventID {
			anchorIdx = i
		}
	}

	if anchorIdx < 0 {
		return chainCandidate{chain: chain}
	}

	lastIdx := len(chain.Transfers) - 1
	cand := chainCandidate{chain: chain, anchorIdx: anchorIdx}

	for _, group := range g {
		start, end, ok := matchContiguousGroup(group.EventIDs, idxByEvent)
		if !ok {
			continue
		}

		if start == 0 && end < anchorIdx {
			cand.upper = pickLongerMatchedGroup(cand.upper, matchedChainGroup{
				group: group,
				start: start,
				end:   end,
			})

			continue
		}

		if start > anchorIdx && end == lastIdx {
			cand.suffix = pickLongerMatchedGroup(cand.suffix, matchedChainGroup{
				group: group,
				start: start,
				end:   end,
			})
		}
	}

	return cand
}

func matchContiguousGroup(eventIDs []string, idxByEvent map[string]int) (int, int, bool) {
	if len(eventIDs) == 0 || len(eventIDs) > len(idxByEvent) {
		return 0, 0, false
	}

	minIdx := len(idxByEvent)
	maxIdx := -1

	for _, id := range eventIDs {
		idx, ok := idxByEvent[id]
		if !ok {
			return 0, 0, false
		}

		minIdx = min(minIdx, idx)
		maxIdx = max(maxIdx, idx)
	}

	if maxIdx-minIdx+1 != len(eventIDs) {
		return 0, 0, false
	}

	return minIdx, maxIdx, true
}

func pickLongerMatchedGroup(cur *matchedChainGroup, next matchedChainGroup) *matchedChainGroup {
	if cur == nil {
		return &next
	}

	curLen := cur.end - cur.start + 1
	nextLen := next.end - next.start + 1

	if nextLen != curLen {
		if nextLen > curLen {
			return &next
		}

		return cur
	}

	if cmp.Compare(next.group.ID.String(), cur.group.ID.String()) < 0 {
		return &next
	}

	return cur
}

func pickBestChainExtension(candidates []chainCandidate, isUpper bool) int {
	if len(candidates) <= 1 {
		return 0
	}

	maxLen := 0
	for _, cand := range candidates {
		maxLen = max(maxLen, len(cand.chain.Transfers))
	}

	top := make([]int, 0, len(candidates))
	for i, cand := range candidates {
		if len(cand.chain.Transfers) == maxLen {
			top = append(top, i)
		}
	}

	if len(top) == 1 {
		return top[0]
	}

	useSuffixDetectedAt := isUpper && allHaveImmediateSuffix(candidates, top)

	bestIdx := top[0]
	for _, idx := range top[1:] {
		if compareExtensionTieBreak(candidates[idx], candidates[bestIdx], isUpper, useSuffixDetectedAt) < 0 {
			bestIdx = idx
		}
	}

	return bestIdx
}

func allHaveImmediateSuffix(candidates []chainCandidate, indices []int) bool {
	for _, idx := range indices {
		cand := candidates[idx]
		if cand.suffix == nil || cand.suffix.start != cand.anchorIdx+1 {
			return false
		}
	}

	return true
}

func compareExtensionTieBreak(a, b chainCandidate, isUpper, useSuffixDetectedAt bool) int {
	aTime, aRest := extensionTieBreakKey(a, isUpper, useSuffixDetectedAt)
	bTime, bRest := extensionTieBreakKey(b, isUpper, useSuffixDetectedAt)

	if n := aTime.Compare(bTime); n != 0 {
		return n
	}

	return compareTransferEventIDs(aRest, bRest)
}

func extensionTieBreakKey(cand chainCandidate, isUpper, useSuffixDetectedAt bool) (time.Time, []ChainTransfer) {
	if !isUpper {
		return cand.chain.Transfers[0].OccurredAt, cand.chain.Transfers[:cand.suffix.start]
	}

	rest := cand.chain.Transfers[cand.upper.end+1:]
	if useSuffixDetectedAt {
		return cand.suffix.group.DetectedAt, rest
	}

	return cand.chain.Transfers[len(cand.chain.Transfers)-1].OccurredAt, rest
}

func compareTransferEventIDs(a, b []ChainTransfer) int {
	n := min(len(a), len(b))
	for i := range n {
		if c := cmp.Compare(a[i].EventID, b[i].EventID); c != 0 {
			return c
		}
	}

	return cmp.Compare(len(a), len(b))
}
