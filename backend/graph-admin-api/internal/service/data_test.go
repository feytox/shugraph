package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
)

type stubDataGraphAPI struct {
	cleanupFn func(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error)
	resetFn   func(ctx context.Context) (domain.DataCleanupResult, error)
}

func (s stubDataGraphAPI) CleanupData(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	return s.cleanupFn(ctx, period)
}

func (s stubDataGraphAPI) ResetData(ctx context.Context) (domain.DataCleanupResult, error) {
	return s.resetFn(ctx)
}

func TestDataServiceCleanupValidation(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	later := now.Add(time.Hour)

	tests := map[string]domain.CleanupPeriod{
		"from equals to": {From: &now, To: &now},
		"from after to":  {From: &later, To: &now},
	}

	for name, period := range tests {
		t.Run(name, func(t *testing.T) {
			svc := NewDataService(stubDataGraphAPI{
				cleanupFn: func(context.Context, domain.CleanupPeriod) (domain.DataCleanupResult, error) {
					t.Fatal("graph-api must not be called on invalid period")
					return domain.DataCleanupResult{}, nil
				},
			}, &sync.Mutex{})

			_, err := svc.Cleanup(t.Context(), period)

			assert.ErrorIs(t, err, domain.ErrInvalidCleanupPeriod)
		})
	}
}

func TestDataServiceCleanupSuccess(t *testing.T) {
	from := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	want := domain.DataCleanupResult{DeletedGroups: 2, DeletedEvents: 5}

	tests := map[string]domain.CleanupPeriod{
		"full period": {From: &from, To: &to},
		"only from":   {From: &from},
		"only to":     {To: &to},
		"empty":       {},
	}

	for name, period := range tests {
		t.Run(name, func(t *testing.T) {
			var gotPeriod domain.CleanupPeriod

			svc := NewDataService(stubDataGraphAPI{
				cleanupFn: func(_ context.Context, p domain.CleanupPeriod) (domain.DataCleanupResult, error) {
					gotPeriod = p
					return want, nil
				},
			}, &sync.Mutex{})

			got, err := svc.Cleanup(t.Context(), period)

			require.NoError(t, err)
			assert.Equal(t, period, gotPeriod)
			assert.Equal(t, want, got)
		})
	}
}

func TestDataServiceReset(t *testing.T) {
	want := domain.DataCleanupResult{DeletedGroups: 4, DeletedEvents: 9}
	svc := NewDataService(stubDataGraphAPI{
		resetFn: func(context.Context) (domain.DataCleanupResult, error) {
			return want, nil
		},
	}, &sync.Mutex{})

	got, err := svc.Reset(t.Context())

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestDataServiceErrors(t *testing.T) {
	lock := &sync.Mutex{}
	svc := NewDataService(stubDataGraphAPI{
		cleanupFn: func(context.Context, domain.CleanupPeriod) (domain.DataCleanupResult, error) {
			return domain.DataCleanupResult{}, domain.ErrGraphAPIUnavailable
		},
		resetFn: func(context.Context) (domain.DataCleanupResult, error) {
			return domain.DataCleanupResult{}, errors.New("boom")
		},
	}, lock)

	_, err := svc.Cleanup(t.Context(), domain.CleanupPeriod{})
	assert.ErrorIs(t, err, domain.ErrGraphAPIUnavailable)

	_, err = svc.Reset(t.Context())
	assert.Error(t, err)

	require.True(t, lock.TryLock())
	lock.Unlock()
}

func TestDataServiceConflictWhileOperationInProgress(t *testing.T) {
	lock := &sync.Mutex{}
	require.True(t, lock.TryLock())

	graphCalled := false
	want := domain.DataCleanupResult{DeletedGroups: 1, DeletedEvents: 3}
	svc := NewDataService(stubDataGraphAPI{
		cleanupFn: func(context.Context, domain.CleanupPeriod) (domain.DataCleanupResult, error) {
			graphCalled = true
			return want, nil
		},
		resetFn: func(context.Context) (domain.DataCleanupResult, error) {
			graphCalled = true
			return want, nil
		},
	}, lock)

	_, err := svc.Cleanup(t.Context(), domain.CleanupPeriod{})
	assert.ErrorIs(t, err, domain.ErrOperationInProgress)

	_, err = svc.Reset(t.Context())
	assert.ErrorIs(t, err, domain.ErrOperationInProgress)
	assert.False(t, graphCalled)

	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	_, err = svc.Cleanup(t.Context(), domain.CleanupPeriod{From: &now, To: &now})
	assert.ErrorIs(t, err, domain.ErrInvalidCleanupPeriod)

	lock.Unlock()

	got, err := svc.Cleanup(t.Context(), domain.CleanupPeriod{})
	require.NoError(t, err)
	assert.Equal(t, want, got)

	got, err = svc.Reset(t.Context())
	require.NoError(t, err)
	assert.Equal(t, want, got)
}
