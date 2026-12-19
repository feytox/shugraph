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
	AddRounds(ctx context.Context, groupID uuid.UUID, rounds []domain.RingRound) error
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

	candidates := a.rules.Ring.Candidates(transfers, link)
	if len(candidates) == 0 {
		return nil
	}

	openRings, err := a.rings.ListOpenGroups(ctx, link)
	if err != nil {
		return err
	}

	for _, ring := range a.rules.DetectRings(candidates, openRings, event.EventID, event.OccurredAt) {
		if err := a.saveRing(ctx, ring, event.OccurredAt); err != nil {
			return fmt.Errorf("assemble ring of accounts %v: %w", ring.AccountIDs, err)
		}
	}

	return nil
}

func (a ringDetector) saveRing(ctx context.Context, ring domain.Ring, eventAt time.Time) error {
	groupID, err := groupAssembly{
		scheme:   domain.GroupSchemeRing,
		eventAt:  eventAt,
		evidence: ring.Evidence(),
		open:     openGroup{id: ring.OpenGroupID, found: ring.HasOpenGroup},
		score:    a.scoreRing(ring.Facts()),
	}.save(ctx, a.groups)
	if err != nil {
		return err
	}

	return a.rings.AddRounds(ctx, groupID, ring.NewRounds)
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
