package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
)

type dataGraphAPI interface {
	CleanupData(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error)
	ResetData(ctx context.Context) (domain.DataCleanupResult, error)
}

type DataService struct {
	graph dataGraphAPI
	lock  *sync.Mutex
}

func NewDataService(graph dataGraphAPI, lock *sync.Mutex) *DataService {
	return &DataService{graph: graph, lock: lock}
}

func (s *DataService) Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	if err := period.Validate(); err != nil {
		return domain.DataCleanupResult{}, err
	}

	if !s.lock.TryLock() {
		return domain.DataCleanupResult{}, domain.ErrOperationInProgress
	}
	defer s.lock.Unlock()

	result, err := s.graph.CleanupData(ctx, period)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("cleanup data in graph-api: %w", err)
	}

	return result, nil
}

func (s *DataService) Reset(ctx context.Context) (domain.DataCleanupResult, error) {
	if !s.lock.TryLock() {
		return domain.DataCleanupResult{}, domain.ErrOperationInProgress
	}
	defer s.lock.Unlock()

	result, err := s.graph.ResetData(ctx)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("reset data in graph-api: %w", err)
	}

	return result, nil
}
