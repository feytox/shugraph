package domain

import (
	"maps"
	"slices"
	"time"
)

type ChainTransfer struct {
	EventID    string
	FromID     string
	ToID       string
	OccurredAt time.Time
	Amount     int64
}

type Chain struct {
	Transfers []ChainTransfer
}

func (c Chain) HopsCount() int {
	return len(c.Transfers)
}

func (c Chain) PreservedPercent() int {
	if len(c.Transfers) == 0 {
		return 0
	}

	first := c.Transfers[0].Amount
	if first <= 0 {
		return 0
	}

	last := c.Transfers[len(c.Transfers)-1].Amount

	return int(last * 100 / first)
}

func (c Chain) Features() ChainFeatures {
	return ChainFeatures{
		HopsCount:        c.HopsCount(),
		PreservedPercent: c.PreservedPercent(),
	}
}

func (c Chain) Evidence() GroupEvidence {
	events := make([]string, 0, len(c.Transfers))
	accounts := make(accountSet, len(c.Transfers)+1)

	for _, transfer := range c.Transfers {
		events = append(events, transfer.EventID)
		accounts[transfer.FromID] = struct{}{}
		accounts[transfer.ToID] = struct{}{}
	}

	slices.Sort(events)

	return GroupEvidence{
		EventIDs:   events,
		AccountIDs: slices.Sorted(maps.Keys(accounts)),
	}
}
