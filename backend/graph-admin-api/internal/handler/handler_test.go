package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type pingerFunc func(ctx context.Context) error

func (f pingerFunc) Ping(ctx context.Context) error {
	return f(ctx)
}

func TestReadyz(t *testing.T) {
	tests := map[string]struct {
		pingErr    error
		wantStatus int
	}{
		"database is up":   {wantStatus: http.StatusOK},
		"database is down": {pingErr: errors.New("connection refused"), wantStatus: http.StatusServiceUnavailable},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			database := pingerFunc(func(context.Context) error { return tt.pingErr })

			rec := serve(t, Deps{Database: database}, http.MethodGet, "/readyz", "")

			assert.Equal(t, tt.wantStatus, rec.Code)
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
