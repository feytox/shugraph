package app

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/metric/noop"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/config"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/service"
)

func TestGraphAPICallKeepsCallerTraceID(t *testing.T) {
	const callerTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"

	forwarded := make(chan string, 1)
	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwarded <- r.Header.Get("traceparent")

		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(graph.Close)

	telemetry := telemetry{meters: noop.NewMeterProvider(), tracers: sdktrace.NewTracerProvider()}
	client, err := newGraphAPIClient(config.GraphAPI{URL: graph.URL}, telemetry)
	require.NoError(t, err)

	router := newRouter(nil, service.NewDataService(client, &sync.Mutex{}), slog.New(slog.DiscardHandler), telemetry)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/admin-api/v1/data/reset", nil)
	request.Header.Set("traceparent", "00-"+callerTraceID+"-00f067aa0ba902b7-01")
	router.ServeHTTP(httptest.NewRecorder(), request)

	select {
	case traceparent := <-forwarded:
		require.True(t, strings.HasPrefix(traceparent, "00-"+callerTraceID+"-"), traceparent)
	default:
		require.FailNow(t, "graph-api was not called")
	}
}
