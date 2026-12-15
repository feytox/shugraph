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
	const scheme = domain.GroupSchemeAddress
	if err := a.groups.LockAssembly(ctx, scheme); err != nil {
		return err
	}

	return a.groups.FreezeStale(ctx, scheme, eventAt.Add(-a.rules.Window))
}

func (a addressDetector) assembleAddress(ctx context.Context, addressID string, eventAt time.Time) error {
	evidence, found, err := a.detectEvidence(ctx, addressID, eventAt)
	if err != nil || !found {
		return err
	}

	groupID, err := a.ensureAddressGroup(ctx, addressID, eventAt)
	if err != nil {
		return err
	}

	if err := a.groups.AddEvidence(ctx, groupID, evidence); err != nil {
		return err
	}

	stats, err := a.groups.RefreshStats(ctx, groupID)
	if err != nil {
		return err
	}

	facts, err := a.addresses.GroupFacts(ctx, groupID)
	if err != nil {
		return err
	}

	risk := a.rules.Risk.ScoreAddress(stats, facts)
	features := domain.SchemeFeatures{
		Address: &domain.AddressFeatures{
			ClientsCount: facts.ClientsCount,
			DevicesCount: facts.DevicesCount,
			BurstMinutes: facts.BurstMinutes,
		},
	}

	return a.groups.UpdateRiskAndFeatures(ctx, groupID, risk, features)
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

func (a addressDetector) ensureAddressGroup(ctx context.Context, addressID string, eventAt time.Time) (uuid.UUID, error) {
	id, found, err := a.addresses.FindOpenGroup(ctx, addressID)
	if err != nil || found {
		return id, err
	}

	stats := domain.GroupStats{FirstEventAt: eventAt, LastEventAt: eventAt}
	risk := a.rules.Risk.ScoreAddress(stats, domain.AddressFacts{})

	group := domain.Group{
		ID:           uuid.New(),
		Scheme:       domain.GroupSchemeAddress,
		RiskScore:    risk.Score,
		RiskParts:    risk.Parts,
		RiskLevel:    risk.Level,
		FirstEventAt: stats.FirstEventAt,
		LastEventAt:  stats.LastEventAt,
	}

	if err := a.groups.Create(ctx, group); err != nil {
		return uuid.Nil, err
	}

	return group.ID, nil
}
