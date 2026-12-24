package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
)

type stubDataService struct {
	cleanupFn func(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error)
	resetFn   func(ctx context.Context) (domain.DataCleanupResult, error)
}

func (s stubDataService) Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	return s.cleanupFn(ctx, period)
}

func (s stubDataService) Reset(ctx context.Context) (domain.DataCleanupResult, error) {
	return s.resetFn(ctx)
}

func TestCleanupData(t *testing.T) {
	from := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	tests := map[string]struct {
		body       string
		wantPeriod domain.CleanupPeriod
	}{
		"with period": {
			body:       `{"from":"2026-12-01T10:00:00Z","to":"2026-12-02T10:00:00Z"}`,
			wantPeriod: domain.CleanupPeriod{From: &from, To: &to},
		},
		"empty json": {
			body:       `{}`,
			wantPeriod: domain.CleanupPeriod{},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var gotPeriod domain.CleanupPeriod

			data := stubDataService{
				cleanupFn: func(_ context.Context, p domain.CleanupPeriod) (domain.DataCleanupResult, error) {
					gotPeriod = p
					return domain.DataCleanupResult{DeletedGroups: 2, DeletedEvents: 8}, nil
				},
			}

			rec := serve(t, Deps{Data: data}, http.MethodPost, "/admin-api/v1/data/cleanup", tt.body)

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.wantPeriod, gotPeriod)
			assert.JSONEq(t, `{"deleted_groups":2,"deleted_events":8}`, rec.Body.String())
		})
	}
}

func TestCleanupDataErrors(t *testing.T) {
	tests := map[string]struct {
		err        error
		wantStatus int
		wantDetail string
	}{
		"invalid cleanup period": {
			err:        domain.ErrInvalidCleanupPeriod,
			wantStatus: http.StatusUnprocessableEntity,
			wantDetail: domain.ErrInvalidCleanupPeriod.Error(),
		},
		"graph-api validation error": {
			err:        fmt.Errorf("cleanup data in graph-api: %w", domain.GraphAPIValidationError{Detail: "invalid range from upstream"}),
			wantStatus: http.StatusUnprocessableEntity,
			wantDetail: "invalid range from upstream",
		},
		"operation in progress": {
			err:        domain.ErrOperationInProgress,
			wantStatus: http.StatusConflict,
			wantDetail: operationInProgressDetail,
		},
		"graph-api unavailable": {
			err:        fmt.Errorf("cleanup data in graph-api: %w", domain.ErrGraphAPIUnavailable),
			wantStatus: http.StatusBadGateway,
			wantDetail: "graph-api is unavailable",
		},
		"unknown error": {
			err:        errors.New("unexpected failure"),
			wantStatus: http.StatusInternalServerError,
			wantDetail: "internal error",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			data := stubDataService{
				cleanupFn: func(context.Context, domain.CleanupPeriod) (domain.DataCleanupResult, error) {
					return domain.DataCleanupResult{}, tt.err
				},
			}

			rec := serve(t, Deps{Data: data}, http.MethodPost, "/admin-api/v1/data/cleanup", `{}`)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), `"detail":"`+tt.wantDetail+`"`)
		})
	}
}

func TestResetData(t *testing.T) {
	data := stubDataService{
		resetFn: func(context.Context) (domain.DataCleanupResult, error) {
			return domain.DataCleanupResult{DeletedGroups: 5, DeletedEvents: 20}, nil
		},
	}

	rec := serve(t, Deps{Data: data}, http.MethodPost, "/admin-api/v1/data/reset", "")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"deleted_groups":5,"deleted_events":20}`, rec.Body.String())
}

func TestResetDataErrors(t *testing.T) {
	tests := map[string]struct {
		err        error
		wantStatus int
		wantDetail string
	}{
		"operation in progress": {
			err:        domain.ErrOperationInProgress,
			wantStatus: http.StatusConflict,
			wantDetail: operationInProgressDetail,
		},
		"graph-api unavailable": {
			err:        fmt.Errorf("reset data in graph-api: %w", domain.ErrGraphAPIUnavailable),
			wantStatus: http.StatusBadGateway,
			wantDetail: "graph-api is unavailable",
		},
		"unknown error": {
			err:        errors.New("unexpected failure"),
			wantStatus: http.StatusInternalServerError,
			wantDetail: "internal error",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			data := stubDataService{
				resetFn: func(context.Context) (domain.DataCleanupResult, error) {
					return domain.DataCleanupResult{}, tt.err
				},
			}

			rec := serve(t, Deps{Data: data}, http.MethodPost, "/admin-api/v1/data/reset", "")

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), `"detail":"`+tt.wantDetail+`"`)
		})
	}
}
