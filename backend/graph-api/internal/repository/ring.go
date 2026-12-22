package repository

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/repository/db"
)

type PgRingRepository struct {
	queries *db.Queries
}

func NewPgRingRepository(tx pgx.Tx) *PgRingRepository {
	return &PgRingRepository{queries: db.New(tx)}
}

func (p *PgRingRepository) ListOpenGroups(ctx context.Context, link domain.TransferLink) ([]domain.OpenRing, error) {
	rows, err := p.queries.ListOpenRingGroupTransfers(ctx, db.ListOpenRingGroupTransfersParams{
		FromAccountID: link.FromAccountID,
		ToAccountID:   link.ToAccountID,
	})
	if err != nil {
		return nil, fmt.Errorf("list open ring groups: %w", err)
	}

	var (
		rings     []domain.OpenRing
		lastRound int32
	)

	for _, row := range rows {
		if len(rings) == 0 || rings[len(rings)-1].GroupID != row.GroupID {
			slices.Sort(row.AccountIds)
			rings = append(rings, domain.OpenRing{GroupID: row.GroupID, AccountIDs: row.AccountIds})
		}

		ring := &rings[len(rings)-1]
		if len(ring.Rounds) == 0 || lastRound != row.RoundNumber {
			ring.Rounds = append(ring.Rounds, nil)
			lastRound = row.RoundNumber
		}

		round := &ring.Rounds[len(ring.Rounds)-1]
		*round = append(*round, domain.RingTransfer{
			TransferLink: domain.TransferLink{
				EventID:       row.EventID,
				FromAccountID: row.FromAccountID,
				ToAccountID:   row.ToAccountID,
			},
			OccurredAt: row.OccurredAt,
			Amount:     row.Amount,
		})
	}

	return rings, nil
}

func (p *PgRingRepository) AddRounds(ctx context.Context, groupID uuid.UUID, rounds []domain.RingRound) error {
	for _, round := range rounds {
		err := p.queries.AddRingRound(ctx, db.AddRingRoundParams{GroupID: groupID, EventIds: round.EventIDs()})
		if err != nil {
			return fmt.Errorf("add ring round: %w", err)
		}
	}

	return nil
}

func (p *PgRingRepository) ListTransfersAround(
	ctx context.Context,
	link domain.TransferLink,
	maxAccounts int,
	window domain.TimeWindow,
) ([]domain.RingTransfer, error) {
	maxHops, err := toInt4(maxAccounts - 1)
	if err != nil {
		return nil, fmt.Errorf("list ring transfers: %w", err)
	}

	rows, err := p.queries.ListRingTransfersAround(ctx, db.ListRingTransfersAroundParams{
		FromAccountID: link.FromAccountID,
		ToAccountID:   link.ToAccountID,
		MaxHops:       maxHops,
		WindowStart:   window.Start,
		WindowEnd:     window.End,
	})
	if err != nil {
		return nil, fmt.Errorf("list ring transfers: %w", err)
	}

	transfers := make([]domain.RingTransfer, 0, len(rows))
	for _, row := range rows {
		transfers = append(transfers, domain.RingTransfer{
			TransferLink: domain.TransferLink{
				EventID:       row.EventID,
				FromAccountID: row.FromAccountID,
				ToAccountID:   row.ToAccountID,
			},
			OccurredAt: row.OccurredAt,
			Amount:     row.Amount,
		})
	}

	return transfers, nil
}
