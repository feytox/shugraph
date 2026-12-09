package graphapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
)

const dataCleanupResultJSON = `{"deleted_groups":3,"deleted_events":12}`

func TestCleanupData(t *testing.T) {
	from := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		assert.Equal(t, "POST /api/v1/admin/data/cleanup", r.Method+" "+r.URL.Path)
		assert.Equal(t, "req-1", r.Header.Get(middleware.RequestIDHeader))
		assert.JSONEq(t, `{"from":"2026-12-01T10:00:00Z","to":"2026-12-02T10:00:00Z"}`, string(body))

		writeJSON(w, http.StatusOK, dataCleanupResultJSON)
	}))
	t.Cleanup(graph.Close)

	ctx := context.WithValue(t.Context(), middleware.RequestIDKey, "req-1")
	result, err := newTestClient(t, graph.URL).CleanupData(ctx, domain.CleanupPeriod{From: &from, To: &to})

	require.NoError(t, err)
	assert.Equal(t, domain.DataCleanupResult{DeletedGroups: 3, DeletedEvents: 12}, result)
}

func TestCleanupDataValidationError(t *testing.T) {
	tests := map[string]struct {
		body       string
		wantDetail string
	}{
		"with detail": {
			body:       `{"title":"Unprocessable Entity","status":422,"detail":"cleanup period start must be before end"}`,
			wantDetail: "cleanup period start must be before end",
		},
		"empty detail": {
			body:       `{"title":"Unprocessable Entity","status":422}`,
			wantDetail: "graph-api validation failed",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/problem+json")
				w.WriteHeader(http.StatusUnprocessableEntity)
				_, _ = io.WriteString(w, tt.body)
			}))
			t.Cleanup(graph.Close)

			_, err := newTestClient(t, graph.URL).CleanupData(t.Context(), domain.CleanupPeriod{})

			var validationErr domain.GraphAPIValidationError
			require.ErrorAs(t, err, &validationErr)
			assert.Equal(t, tt.wantDetail, validationErr.Error())
		})
	}
}

func TestCleanupDataGraphAPIUnavailable(t *testing.T) {
	tests := map[string]http.HandlerFunc{
		"error status":       func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) },
		"201 instead of 200": func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusCreated, dataCleanupResultJSON) },
		"timeout":            waitForClientGone,
	}

	for name, handler := range tests {
		t.Run(name, func(t *testing.T) {
			graph := httptest.NewServer(handler)
			t.Cleanup(graph.Close)

			_, err := newTestClient(t, graph.URL).CleanupData(t.Context(), domain.CleanupPeriod{})

			assert.ErrorIs(t, err, domain.ErrGraphAPIUnavailable)
		})
	}
}

func TestResetData(t *testing.T) {
	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST /api/v1/admin/data/reset", r.Method+" "+r.URL.Path)
		assert.Equal(t, "req-2", r.Header.Get(middleware.RequestIDHeader))

		writeJSON(w, http.StatusOK, dataCleanupResultJSON)
	}))
	t.Cleanup(graph.Close)

	ctx := context.WithValue(t.Context(), middleware.RequestIDKey, "req-2")
	result, err := newTestClient(t, graph.URL).ResetData(ctx)

	require.NoError(t, err)
	assert.Equal(t, domain.DataCleanupResult{DeletedGroups: 3, DeletedEvents: 12}, result)
}

func TestResetDataGraphAPIUnavailable(t *testing.T) {
	tests := map[string]http.HandlerFunc{
		"error status": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) },
		"timeout":      waitForClientGone,
	}

	for name, handler := range tests {
		t.Run(name, func(t *testing.T) {
			graph := httptest.NewServer(handler)
			t.Cleanup(graph.Close)

			_, err := newTestClient(t, graph.URL).ResetData(t.Context())

			assert.ErrorIs(t, err, domain.ErrGraphAPIUnavailable)
		})
	}
}
