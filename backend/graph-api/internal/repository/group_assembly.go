package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/metrics"
	"github.com/feytox/shugraph/backend/graph-api/internal/repository/db"
)

type PgGroupAssemblyRepository struct {
	queries *db.Queries
}

func NewPgGroupAssemblyRepository(tx pgx.Tx) *PgGroupAssemblyRepository {
	return &PgGroupAssemblyRepository{queries: db.New(tx)}
}

func (p *PgGroupAssemblyRepository) LockIngestionShared(ctx context.Context) error {
	if err := p.queries.LockIngestionShared(ctx); err != nil {
		return fmt.Errorf("lock ingestion shared: %w", err)
	}

	return nil
}

func (p *PgGroupAssemblyRepository) LockIngestionExclusive(ctx context.Context) error {
	if err := p.queries.LockIngestionExclusive(ctx); err != nil {
		return fmt.Errorf("lock ingestion exclusive: %w", err)
	}

	return nil
}

func (p *PgGroupAssemblyRepository) LockAssembly(ctx context.Context, scheme domain.GroupScheme) error {
	var lockKey int64

	switch scheme {
	case domain.GroupSchemeFarm:
		lockKey = 1
	case domain.GroupSchemeAddress:
		lockKey = 2
	case domain.GroupSchemeChain:
		lockKey = 3
	case domain.GroupSchemeRing:
		lockKey = 4
	default:
		return fmt.Errorf("unknown group scheme %q", scheme)
	}

	if err := p.queries.LockGroupAssembly(ctx, lockKey); err != nil {
		return fmt.Errorf("lock group assembly for %s: %w", scheme, err)
	}

	return nil
}

func (p *PgGroupAssemblyRepository) FreezeStale(ctx context.Context, scheme domain.GroupScheme, staleBefore time.Time) error {
	if err := p.queries.FreezeStaleGroups(ctx, db.FreezeStaleGroupsParams{
		Scheme:      string(scheme),
		StaleBefore: staleBefore,
	}); err != nil {
		return fmt.Errorf("freeze stale %s groups: %w", scheme, err)
	}

	return nil
}

func (p *PgGroupAssemblyRepository) Create(ctx context.Context, group domain.Group) error {
	riskScore, err := toInt4(group.RiskScore)
	if err != nil {
		return fmt.Errorf("insert group risk score: %w", err)
	}

	accountsCount, err := toInt4(group.AccountsCount)
	if err != nil {
		return fmt.Errorf("insert group accounts count: %w", err)
	}

	err = p.queries.InsertGroup(ctx, db.InsertGroupParams{
		ID:            group.ID,
		Scheme:        string(group.Scheme),
		RiskScore:     riskScore,
		RiskParts:     group.RiskParts,
		RiskLevel:     string(group.RiskLevel),
		FirstEventAt:  group.FirstEventAt,
		LastEventAt:   group.LastEventAt,
		AccountsCount: accountsCount,
		TotalAmount:   group.TotalAmount,
	})
	if err != nil {
		return fmt.Errorf("insert group: %w", err)
	}

	metrics.Default().GroupFound(ctx, string(group.Scheme))

	return nil
}

func (p *PgGroupAssemblyRepository) AddEvidence(ctx context.Context, groupID uuid.UUID, evidence domain.GroupEvidence) error {
	err := p.queries.AddGroupEvents(ctx, db.AddGroupEventsParams{GroupID: groupID, EventIds: evidence.EventIDs})
	if err != nil {
		return fmt.Errorf("add group events: %w", err)
	}

	err = p.queries.AddGroupMembers(ctx, db.AddGroupMembersParams{GroupID: groupID, AccountIds: evidence.AccountIDs})
	if err != nil {
		return fmt.Errorf("add group members: %w", err)
	}

	return nil
}

func (p *PgGroupAssemblyRepository) RefreshStats(ctx context.Context, groupID uuid.UUID) (domain.GroupStats, error) {
	row, err := p.queries.RefreshGroupStats(ctx, groupID)
	if err != nil {
		return domain.GroupStats{}, fmt.Errorf("refresh group stats: %w", err)
	}

	return domain.GroupStats{
		FirstEventAt:  row.FirstEventAt,
		LastEventAt:   row.LastEventAt,
		AccountsCount: int(row.AccountsCount),
		TotalAmount:   row.TotalAmount,
	}, nil
}

func (p *PgGroupAssemblyRepository) UpdateRiskAndFeatures(ctx context.Context, groupID uuid.UUID, risk domain.Risk, features domain.SchemeFeatures) error {
	score, err := toInt4(risk.Score)
	if err != nil {
		return fmt.Errorf("update group risk score: %w", err)
	}

	encodedFeatures, err := json.Marshal(features)
	if err != nil {
		return fmt.Errorf("encode group features: %w", err)
	}

	err = p.queries.UpdateGroupRiskAndFeatures(ctx, db.UpdateGroupRiskAndFeaturesParams{
		GroupID:   groupID,
		RiskScore: score,
		RiskParts: risk.Parts,
		RiskLevel: string(risk.Level),
		Features:  encodedFeatures,
	})
	if err != nil {
		return fmt.Errorf("update group risk and features: %w", err)
	}

	return nil
}

func toInt4(n int) (int32, error) {
	if n < math.MinInt32 || n > math.MaxInt32 {
		return 0, fmt.Errorf("%d is out of int4 range", n)
	}

	return int32(n), nil
}
