package service

import (
	"context"
	"fmt"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

var allSchemes = []domain.GroupScheme{
	domain.GroupSchemeFarm,
	domain.GroupSchemeAddress,
	domain.GroupSchemeChain,
	domain.GroupSchemeRing,
}

type dataRepository interface {
	Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error)
	Reset(ctx context.Context) (domain.DataCleanupResult, error)
}

type dataLocker interface {
	groupAssemblyLocker
	LockIngestionExclusive(ctx context.Context) error
}

type DataRepositories struct {
	Data   dataRepository
	Locker dataLocker
}

type DataService struct {
	transactor Transactor[DataRepositories]
}

func NewDataService(transactor Transactor[DataRepositories]) *DataService {
	return &DataService{transactor: transactor}
}

func (s *DataService) Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	if err := period.Validate(); err != nil {
		return domain.DataCleanupResult{}, err
	}

	var result domain.DataCleanupResult

	err := s.transactor(ctx, func(r DataRepositories) error {
		if err := lockAllForDataMutation(ctx, r.Locker); err != nil {
			return err
		}

		var err error

		result, err = r.Data.Cleanup(ctx, period)

		return err
	})
	if err != nil {
		return domain.DataCleanupResult{}, err
	}

	return result, nil
}

func (s *DataService) Reset(ctx context.Context) (domain.DataCleanupResult, error) {
	var result domain.DataCleanupResult

	err := s.transactor(ctx, func(r DataRepositories) error {
		if err := lockAllForDataMutation(ctx, r.Locker); err != nil {
			return err
		}

		var err error

		result, err = r.Data.Reset(ctx)

		return err
	})
	if err != nil {
		return domain.DataCleanupResult{}, err
	}

	return result, nil
}

func lockAllForDataMutation(ctx context.Context, locker dataLocker) error {
	if err := locker.LockIngestionExclusive(ctx); err != nil {
		return fmt.Errorf("lock ingestion exclusively: %w", err)
	}

	for _, scheme := range allSchemes {
		if err := locker.LockAssembly(ctx, scheme); err != nil {
			return fmt.Errorf("lock scheme %s: %w", scheme, err)
		}
	}

	return nil
}
