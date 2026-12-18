package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/repository/db"
)

type PgAddressRepository struct {
	queries *db.Queries
}

func NewPgAddressRepository(tx pgx.Tx) *PgAddressRepository {
	return &PgAddressRepository{queries: db.New(tx)}
}

func (p *PgAddressRepository) FindOpenGroup(ctx context.Context, addressID string) (uuid.UUID, bool, error) {
	ids, err := p.queries.FindOpenAddressGroups(ctx, addressID)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("find open address group: %w", err)
	}

	switch len(ids) {
	case 0:
		return uuid.Nil, false, nil
	case 1:
		return ids[0], true, nil
	default:
		return uuid.Nil, false, fmt.Errorf("find open address group: address %s has several open groups", addressID)
	}
}

func (p *PgAddressRepository) ListRecentAccountAddresses(
	ctx context.Context,
	accountID string,
	window domain.TimeWindow,
) ([]string, error) {
	addresses, err := p.queries.ListRecentAccountAddresses(ctx, db.ListRecentAccountAddressesParams{
		AccountID:   accountID,
		WindowStart: window.Start,
		WindowEnd:   window.End,
	})
	if err != nil {
		return nil, fmt.Errorf("list recent account addresses: %w", err)
	}

	return addresses, nil
}

func (p *PgAddressRepository) GroupFacts(ctx context.Context, groupID uuid.UUID) (domain.AddressFacts, error) {
	row, err := p.queries.GetAddressGroupFacts(ctx, groupID)
	if err != nil {
		return domain.AddressFacts{}, fmt.Errorf("get address group facts: %w", err)
	}

	return domain.AddressFacts{
		ClientsCount: int(row.ClientsCount),
		DevicesCount: int(row.DevicesCount),
		BurstMinutes: int(row.BurstMinutes),
	}, nil
}

func (p *PgAddressRepository) ListLogins(
	ctx context.Context,
	addressID string,
	window domain.TimeWindow,
) ([]domain.AddressLogin, error) {
	rows, err := p.queries.ListAddressLogins(ctx, db.ListAddressLoginsParams{
		AddressID:   addressID,
		WindowStart: window.Start,
		WindowEnd:   window.End,
	})
	if err != nil {
		return nil, fmt.Errorf("list address logins: %w", err)
	}

	logins := make([]domain.AddressLogin, 0, len(rows))
	for _, row := range rows {
		logins = append(logins, domain.AddressLogin(row))
	}

	return logins, nil
}

func (p *PgAddressRepository) ListOpenGroupLogins(ctx context.Context, addressID string) ([]domain.AddressLogin, error) {
	rows, err := p.queries.ListOpenAddressGroupLogins(ctx, addressID)
	if err != nil {
		return nil, fmt.Errorf("list open address group logins: %w", err)
	}

	logins := make([]domain.AddressLogin, 0, len(rows))
	for _, row := range rows {
		logins = append(logins, domain.AddressLogin(row))
	}

	return logins, nil
}

func (p *PgAddressRepository) ListTransfers(
	ctx context.Context,
	fromAccountIDs []string,
	window domain.TimeWindow,
) ([]domain.AddressTransfer, error) {
	rows, err := p.queries.ListAddressTransfers(ctx, db.ListAddressTransfersParams{
		FromAccountIds: fromAccountIDs,
		WindowStart:    window.Start,
		WindowEnd:      window.End,
	})
	if err != nil {
		return nil, fmt.Errorf("list address transfers: %w", err)
	}

	transfers := make([]domain.AddressTransfer, 0, len(rows))
	for _, row := range rows {
		transfers = append(transfers, domain.AddressTransfer{
			TransferLink: domain.TransferLink{
				EventID:       row.EventID,
				FromAccountID: row.FromAccountID,
				ToAccountID:   row.ToAccountID,
			},
			OccurredAt: row.OccurredAt,
		})
	}

	return transfers, nil
}
