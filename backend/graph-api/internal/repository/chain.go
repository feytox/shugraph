package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/repository/db"
)

type PgChainRepository struct {
	queries *db.Queries
}

func NewPgChainRepository(tx pgx.Tx) *PgChainRepository {
	return &PgChainRepository{queries: db.New(tx)}
}

func (p *PgChainRepository) ListPrevTransfers(ctx context.Context, query domain.ChainTransferQuery) ([]domain.ChainTransfer, error) {
	rows, err := p.queries.ListPrevTransfers(ctx, db.ListPrevTransfersParams{
		AccountID:   query.AccountID,
		MinAmount:   query.Amount.Min,
		MaxAmount:   query.Amount.Max,
		WindowStart: query.Window.Start,
		WindowEnd:   query.Window.End,
	})
	if err != nil {
		return nil, fmt.Errorf("list prev chain transfers: %w", err)
	}

	transfers := make([]domain.ChainTransfer, 0, len(rows))
	for _, row := range rows {
		transfers = append(transfers, domain.ChainTransfer{
			EventID:    row.EventID,
			FromID:     row.FromAccountID,
			ToID:       row.ToAccountID,
			OccurredAt: row.OccurredAt,
			Amount:     row.Amount,
		})
	}

	return transfers, nil
}

func (p *PgChainRepository) ListNextTransfers(ctx context.Context, query domain.ChainTransferQuery) ([]domain.ChainTransfer, error) {
	rows, err := p.queries.ListNextTransfers(ctx, db.ListNextTransfersParams{
		AccountID:   query.AccountID,
		MinAmount:   query.Amount.Min,
		MaxAmount:   query.Amount.Max,
		WindowStart: query.Window.Start,
		WindowEnd:   query.Window.End,
	})
	if err != nil {
		return nil, fmt.Errorf("list next chain transfers: %w", err)
	}

	transfers := make([]domain.ChainTransfer, 0, len(rows))
	for _, row := range rows {
		transfers = append(transfers, domain.ChainTransfer{
			EventID:    row.EventID,
			FromID:     row.FromAccountID,
			ToID:       row.ToAccountID,
			OccurredAt: row.OccurredAt,
			Amount:     row.Amount,
		})
	}

	return transfers, nil
}

func (p *PgChainRepository) ListOpenGroups(ctx context.Context, eventIDs []string) ([]domain.OpenChainGroup, error) {
	if len(eventIDs) == 0 {
		return nil, nil
	}

	rows, err := p.queries.ListOpenGroups(ctx, eventIDs)
	if err != nil {
		return nil, fmt.Errorf("list open chain groups: %w", err)
	}

	groups := make([]domain.OpenChainGroup, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, domain.OpenChainGroup{
			ID:         row.ID,
			DetectedAt: row.DetectedAt,
			EventIDs:   row.EventIds,
		})
	}

	return groups, nil
}
