//go:build integration

package app

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/require"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/config"
)

func TestRunScenarioIntegration(t *testing.T) {
	graphAPIStatus := &atomic.Int32{}
	srv := startServer(t, startFakeGraphAPI(t, graphAPIStatus))

	t.Run("scenarios is run", func(t *testing.T) {
		graphAPIStatus.Store(http.StatusOK)

		rec := request(t, srv, http.MethodPost, "/admin-api/v1/scenarios/fast_chain/run")
		require.Equal(t, http.StatusAccepted, rec.Code)
	})

	t.Run("non exist scenario send not found", func(t *testing.T) {
		graphAPIStatus.Store(http.StatusAccepted)

		rec := request(t, srv, http.MethodPost, "/admin-api/v1/scenarios/nonexistent_scenario/run")
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func startFakeGraphAPI(t *testing.T, status *atomic.Int32) string {
	t.Helper()

	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(int(status.Load()))
	}))
	t.Cleanup(graph.Close)

	return graph.URL
}

func startServer(t *testing.T, graphAPIURL string) *server {
	t.Helper()

	cfg, err := env.ParseAsWithOptions[config.Serve](env.Options{Environment: map[string]string{
		"GRAPH_API_URL": graphAPIURL,
	}})
	require.NoError(t, err)

	log := slog.New(slog.DiscardHandler)

	srv, err := newServer(cfg, log)
	require.NoError(t, err)

	return srv
}

func request(t *testing.T, srv *server, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	return rec
}
