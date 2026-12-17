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
}

func NewDataService(graph dataGraphAPI) *DataService {
	return &DataService{graph: graph}
}

func (s *DataService) Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	if err := period.Validate(); err != nil {
		return domain.DataCleanupResult{}, err
	}

	result, err := s.graph.CleanupData(ctx, period)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("cleanup data in graph-api: %w", err)
	}

	return result, nil
}

func (s *DataService) Reset(ctx context.Context) (domain.DataCleanupResult, error) {
	result, err := s.graph.ResetData(ctx)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("reset data in graph-api: %w", err)
	}

	return result, nil
}
