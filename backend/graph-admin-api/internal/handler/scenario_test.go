package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
	"github.com/stretchr/testify/assert"
)

type scenarioServiceMock struct {
	ScenarioService
	run func(scenarioID string, delay time.Duration) error
}

func (m scenarioServiceMock) Run(_ context.Context, scenarioID string, delay time.Duration) error {
	return m.run(scenarioID, delay)
}

func TestScenarioHandlerRun(t *testing.T) {
	tests := map[string]struct {
		mockRun    func(scenarioID string, delay time.Duration) error
		url        string
		wantStatus int
		wantDetail string
	}{
		"success": {
			mockRun: func(scenarioID string, delay time.Duration) error {
				assert.Equal(t, "my-scenario", scenarioID)
				assert.Equal(t, 2*time.Second, delay)

				return nil
			},
			url:        "/admin-api/v1/scenarios/my-scenario/run?delay_s=2",
			wantStatus: http.StatusAccepted,
		},
		"scenario not found": {
			mockRun: func(string, time.Duration) error {
				return domain.ErrScenarioNotFound
			},
			url:        "/admin-api/v1/scenarios/unknown-scenario/run",
			wantStatus: http.StatusNotFound,
		},
		"operation in progress": {
			mockRun: func(string, time.Duration) error {
				return domain.ErrOperationInProgress
			},
			url:        "/admin-api/v1/scenarios/my-scenario/run",
			wantStatus: http.StatusConflict,
			wantDetail: operationInProgressDetail,
		},
		"scenario format error": {
			mockRun: func(scenarioID string, delay time.Duration) error {
				return fmt.Errorf("prepare scenario")
			},
			url:        "/admin-api/v1/scenarios/my-broken-scenario/run",
			wantStatus: http.StatusInternalServerError,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			scenarios := scenarioServiceMock{run: tt.mockRun}

			rec := serve(t, Deps{Scenarios: scenarios}, http.MethodPost, tt.url, "")

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantDetail != "" {
				assert.Contains(t, rec.Body.String(), `"detail":"`+tt.wantDetail+`"`)
			}
		})
	}
}

func serve(t *testing.T, deps Deps, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	deps.Log = slog.New(slog.DiscardHandler)
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	New(deps).ServeHTTP(rec, req)

	return rec
}
