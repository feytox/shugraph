package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type groupAssemblyRepository interface {
	groupAssemblyLocker
	LockIngestionShared(ctx context.Context) error
	FreezeStale(ctx context.Context, scheme domain.GroupScheme, staleBefore time.Time) error
	Create(ctx context.Context, group domain.Group) error
	AddEvidence(ctx context.Context, groupID uuid.UUID, evidence domain.GroupEvidence) error
	RefreshStats(ctx context.Context, groupID uuid.UUID) (domain.GroupStats, error)
	UpdateRiskAndFeatures(ctx context.Context, groupID uuid.UUID, risk domain.Risk, features domain.SchemeFeatures) error
}

type groupScore func(ctx context.Context, groupID uuid.UUID, stats domain.GroupStats) (domain.Risk, domain.SchemeFeatures, error)

type openGroup struct {
	id    uuid.UUID
	found bool
}

type groupAssembly struct {
	scheme   domain.GroupScheme
	eventAt  time.Time
	evidence domain.GroupEvidence
	open     openGroup
	score    groupScore
}

func lockAndFreezeStale(
	ctx context.Context,
	groups groupAssemblyRepository,
	scheme domain.GroupScheme,
	staleBefore time.Time,
) error {
	if err := groups.LockAssembly(ctx, scheme); err != nil {
		return err
	}

	return groups.FreezeStale(ctx, scheme, staleBefore)
}

func (a groupAssembly) save(ctx context.Context, groups groupAssemblyRepository) (uuid.UUID, error) {
	groupID, err := a.ensureGroup(ctx, groups)
	if err != nil {
		return uuid.Nil, err
	}

	if err := groups.AddEvidence(ctx, groupID, a.evidence); err != nil {
		return uuid.Nil, err
	}

	stats, err := groups.RefreshStats(ctx, groupID)
	if err != nil {
		return uuid.Nil, err
	}

	risk, features, err := a.score(ctx, groupID, stats)
	if err != nil {
		return uuid.Nil, err
	}

	return groupID, groups.UpdateRiskAndFeatures(ctx, groupID, risk, features)
}

func (a groupAssembly) ensureGroup(ctx context.Context, groups groupAssemblyRepository) (uuid.UUID, error) {
	if a.open.found {
		return a.open.id, nil
	}

	group := domain.Group{
		ID:           uuid.New(),
		Scheme:       a.scheme,
		RiskParts:    json.RawMessage(`{}`),
		RiskLevel:    domain.RiskLevelLow,
		FirstEventAt: a.eventAt,
		LastEventAt:  a.eventAt,
	}

	if err := groups.Create(ctx, group); err != nil {
		return uuid.Nil, err
	}

	return group.ID, nil
}
