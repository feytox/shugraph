package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type addressRepository interface {
	FindOpenGroup(ctx context.Context, addressID string) (id uuid.UUID, found bool, err error)
	ListRecentAccountAddresses(ctx context.Context, accountID string, window domain.TimeWindow) ([]string, error)
	ListLogins(ctx context.Context, addressID string, window domain.TimeWindow) ([]domain.AddressLogin, error)
	ListOpenGroupLogins(ctx context.Context, addressID string) ([]domain.AddressLogin, error)
	ListTransfers(ctx context.Context, fromAccountIDs []string, window domain.TimeWindow) ([]domain.AddressTransfer, error)
	GroupFacts(ctx context.Context, groupID uuid.UUID) (domain.AddressFacts, error)
}

type addressDetector struct {
	rules     domain.GroupRules
	groups    groupAssemblyRepository
	addresses addressRepository
}

func (a addressDetector) AfterLogin(ctx context.Context, event domain.LoginEvent) error {
	if err := a.prepare(ctx, event.OccurredAt); err != nil {
		return err
	}

	if err := a.assembleAddress(ctx, event.AddressID, event.OccurredAt); err != nil {
		return fmt.Errorf("assemble address group on %s: %w", event.AddressID, err)
	}

	return nil
}

func (a addressDetector) AfterTransfer(ctx context.Context, event domain.TransferEvent) error {
	if err := a.prepare(ctx, event.OccurredAt); err != nil {
		return err
	}

	around := domain.TimeWindow{Start: event.OccurredAt.Add(-a.rules.Window), End: event.OccurredAt.Add(a.rules.Window)}

	addresses, err := a.addresses.ListRecentAccountAddresses(ctx, event.FromAccountID, around)
	if err != nil {
		return err
	}

	for _, addressID := range addresses {
		if err := a.assembleAddress(ctx, addressID, event.OccurredAt); err != nil {
			return fmt.Errorf("assemble address group on %s: %w", addressID, err)
		}
	}

	return nil
}

func (a addressDetector) prepare(ctx context.Context, eventAt time.Time) error {
	return lockAndFreezeStale(ctx, a.groups, domain.GroupSchemeAddress, eventAt.Add(-a.rules.Window))
}

func (a addressDetector) assembleAddress(ctx context.Context, addressID string, eventAt time.Time) error {
	evidence, found, err := a.detectEvidence(ctx, addressID, eventAt)
	if err != nil || !found {
		return err
	}

	groupID, found, err := a.addresses.FindOpenGroup(ctx, addressID)
	if err != nil {
		return err
	}

	_, err = groupAssembly{
		scheme:   domain.GroupSchemeAddress,
		eventAt:  eventAt,
		evidence: evidence,
		open:     openGroup{id: groupID, found: found},
		score:    a.score,
	}.save(ctx, a.groups)

	return err
}

func (a addressDetector) detectEvidence(
	ctx context.Context,
	addressID string,
	eventAt time.Time,
) (evidence domain.GroupEvidence, found bool, err error) {
	around := domain.TimeWindow{Start: eventAt.Add(-a.rules.Window), End: eventAt.Add(a.rules.Window)}

	logins, err := a.addresses.ListLogins(ctx, addressID, around)
	if err != nil {
		return domain.GroupEvidence{}, false, err
	}

	candidates := a.rules.DetectAddress(logins, eventAt)
	if len(candidates) == 0 {
		return domain.GroupEvidence{}, false, nil
	}

	transfers, err := a.addresses.ListTransfers(ctx, domain.AddressAccountIDs(candidates), around)
	if err != nil {
		return domain.GroupEvidence{}, false, err
	}

	openGroupLogins, err := a.addresses.ListOpenGroupLogins(ctx, addressID)
	if err != nil {
		return domain.GroupEvidence{}, false, err
	}

	evidence, found = a.rules.BestAddressEvidence(logins, transfers, openGroupLogins, eventAt)

	return evidence, found, nil
}

func (a addressDetector) score(
	ctx context.Context,
	groupID uuid.UUID,
	stats domain.GroupStats,
) (domain.Risk, domain.SchemeFeatures, error) {
	facts, err := a.addresses.GroupFacts(ctx, groupID)
	if err != nil {
		return domain.Risk{}, domain.SchemeFeatures{}, err
	}

	features := domain.SchemeFeatures{Address: &domain.AddressFeatures{
		ClientsCount: facts.ClientsCount,
		DevicesCount: facts.DevicesCount,
		BurstMinutes: facts.BurstMinutes,
	}}

	return a.rules.Risk.ScoreAddress(stats, facts), features, nil
}
