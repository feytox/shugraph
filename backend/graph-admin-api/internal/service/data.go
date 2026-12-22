package service

import (
	"context"
	"fmt"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
)

type dataGraphAPI interface {
	CleanupData(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error)
	ResetData(ctx context.Context) (domain.DataCleanupResult, error)
}

type DataService struct {
	graph dataGraphAPI
	lock  *RunLock
}

func NewDataService(graph dataGraphAPI, lock *RunLock) *DataService {
	return &DataService{graph: graph, lock: lock}
}

func (s *DataService) Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	if err := period.Validate(); err != nil {
		return domain.DataCleanupResult{}, err
	}

	unlock, ok := s.lock.TryLock()
	if !ok {
		return domain.DataCleanupResult{}, domain.ErrScenarioRunning
	}
	defer unlock()

	result, err := s.graph.CleanupData(ctx, period)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("cleanup data in graph-api: %w", err)
	}

	return result, nil
}

func (s *DataService) Reset(ctx context.Context) (domain.DataCleanupResult, error) {
	unlock, ok := s.lock.TryLock()
	if !ok {
		return domain.DataCleanupResult{}, domain.ErrScenarioRunning
	}
	defer unlock()

	result, err := s.graph.ResetData(ctx)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("reset data in graph-api: %w", err)
	}

	return result, nil
}
