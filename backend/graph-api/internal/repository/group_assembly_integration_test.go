//go:build integration

package repository_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/repository"
)

func TestGroupAssemblyRepository_FreezeStaleKeepsOtherSchemesOpen(t *testing.T) {
	truncate(t, "groups")

	err := pgx.BeginFunc(t.Context(), testPool, func(tx pgx.Tx) error {
		repo := repository.NewPgGroupAssemblyRepository(tx)

		for n, scheme := range []domain.GroupScheme{domain.GroupSchemeFarm, domain.GroupSchemeRing} {
			err := repo.Create(t.Context(), domain.Group{
				ID:           groupID(n + 1),
				Scheme:       scheme,
				RiskParts:    []byte(`{}`),
				RiskLevel:    domain.RiskLevelLow,
				FirstEventAt: seedBase,
				LastEventAt:  seedBase,
			})
			if err != nil {
				return err
			}
		}

		return repo.FreezeStale(t.Context(), domain.GroupSchemeFarm, seedBase.Add(time.Minute))
	})
	require.NoError(t, err)

	groups := repository.NewPgGroupRepository(testPool)

	farm, err := groups.Get(t.Context(), groupID(1))
	require.NoError(t, err)
	require.True(t, farm.IsFrozen)

	ring, err := groups.Get(t.Context(), groupID(2))
	require.NoError(t, err)
	require.False(t, ring.IsFrozen)
}
