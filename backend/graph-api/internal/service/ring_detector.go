package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type ringRepository interface {
	ListOpenGroups(ctx context.Context, link domain.TransferLink) ([]domain.OpenRing, error)
	ListTransfersAround(
		ctx context.Context,
		link domain.TransferLink,
		maxAccounts int,
		window domain.TimeWindow,
	) ([]domain.RingTransfer, error)
}

type ringDetector struct {
	rules  domain.GroupRules
	groups groupAssemblyRepository
	rings  ringRepository
}

func (a ringDetector) AfterLogin(ctx context.Context, event domain.LoginEvent) error {
	return a.prepare(ctx, event.OccurredAt)
}

func (a ringDetector) AfterTransfer(ctx context.Context, event domain.TransferEvent) error {
	if err := a.prepare(ctx, event.OccurredAt); err != nil {
		return err
	}

	link := domain.TransferLink{
		EventID:       event.EventID,
		FromAccountID: event.FromAccountID,
		ToAccountID:   event.ToAccountID,
	}
	around := domain.TimeWindow{Start: event.OccurredAt.Add(-a.rules.Window), End: event.OccurredAt.Add(a.rules.Window)}

	transfers, err := a.rings.ListTransfersAround(ctx, link, a.rules.Ring.MaxAccounts, around)
	if err != nil {
		return err
	}

	accountSets := a.rules.Ring.AccountSets(transfers, link)
	if len(accountSets) == 0 {
		return nil
	}

	openRings, err := a.rings.ListOpenGroups(ctx, link)
	if err != nil {
		return err
	}

	byLink := domain.NewRingTransferIndex(transfers)

	for _, accountIDs := range accountSets {
		openRing, found := domain.FindOpenRing(openRings, accountIDs)

		ring, ok := a.rules.DetectRing(accountIDs, byLink.Among(accountIDs), openRing.Transfers, event.EventID)
		if !ok {
			continue
		}

		assembly := groupAssembly{
			scheme:   domain.GroupSchemeRing,
			eventAt:  event.OccurredAt,
			evidence: ring.Evidence(),
			findOpen: func(context.Context) (uuid.UUID, bool, error) { return openRing.GroupID, found, nil },
			score:    a.scoreRing(ring.Facts()),
		}
		if err := assembly.save(ctx, a.groups); err != nil {
			return fmt.Errorf("assemble ring of accounts %v: %w", accountIDs, err)
		}
	}

	return nil
}

func (a ringDetector) prepare(ctx context.Context, eventAt time.Time) error {
	return lockAndFreezeStale(ctx, a.groups, domain.GroupSchemeRing, eventAt.Add(-a.rules.Window))
}

func (a ringDetector) scoreRing(facts domain.RingFacts) groupScore {
	return func(_ context.Context, _ uuid.UUID, stats domain.GroupStats) (domain.Risk, domain.SchemeFeatures, error) {
		features := domain.SchemeFeatures{Ring: &domain.RingFeatures{
			RoundsCount:      facts.RoundsCount,
			PreservedPercent: facts.PreservedPercent,
		}}

		return a.rules.Risk.ScoreRing(stats, facts), features, nil
	}
}
