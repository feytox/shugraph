package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/repository/db"
)

type PgDataRepository struct {
	queries *db.Queries
}

func NewPgDataRepository(tx pgx.Tx) *PgDataRepository {
	return &PgDataRepository{queries: db.New(tx)}
}

func (p *PgDataRepository) Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	from := toPgTimestamptz(period.From)
	to := toPgTimestamptz(period.To)

	deletedGroups, err := p.queries.DeleteUnresolvedGroupsInPeriod(ctx, db.DeleteUnresolvedGroupsInPeriodParams{
		FromTime: from,
		ToTime:   to,
	})
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete unresolved groups: %w", err)
	}

	deletedEvents, err := p.queries.DeleteUnlinkedEventsInPeriod(ctx, db.DeleteUnlinkedEventsInPeriodParams{
		FromTime: from,
		ToTime:   to,
	})
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete unlinked events: %w", err)
	}

	return domain.DataCleanupResult{
		DeletedGroups: deletedGroups,
		DeletedEvents: deletedEvents,
	}, nil
}

func (p *PgDataRepository) Reset(ctx context.Context) (domain.DataCleanupResult, error) {
	deletedGroups, err := p.queries.DeleteAllGroups(ctx)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete all groups: %w", err)
	}

	deletedEvents, err := p.queries.DeleteAllEvents(ctx)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete all events: %w", err)
	}

	if err := p.queries.DeleteAllAccounts(ctx); err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete all accounts: %w", err)
	}

	if err := p.queries.DeleteAllClients(ctx); err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete all clients: %w", err)
	}

	if err := p.queries.DeleteAllDevices(ctx); err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete all devices: %w", err)
	}

	if err := p.queries.DeleteAllNetworkAddresses(ctx); err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("delete all network addresses: %w", err)
	}

	return domain.DataCleanupResult{
		DeletedGroups: deletedGroups,
		DeletedEvents: deletedEvents,
	}, nil
}

func toPgTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}

	return pgtype.Timestamptz{Time: *t, Valid: true}
}
