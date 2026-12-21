package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestEventCountersStartAtZeroForEveryResult(t *testing.T) {
	reader := sdkmetric.NewManualReader()

	_, err := newEventMetrics(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	require.NoError(t, err)

	var collected metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &collected))
	require.Len(t, collected.ScopeMetrics, 1)

	accepted := collected.ScopeMetrics[0].Metrics[0]
	require.Equal(t, "shugraph.events.accepted", accepted.Name)

	points := accepted.Data.(metricdata.Sum[int64]).DataPoints
	require.Len(t, points, len(countedEventTypes)*len(acceptanceStatuses))

	for _, point := range points {
		require.Zero(t, point.Value)
	}
}

func TestRequestMetricsUseRoutePattern(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	router := newTestRouter(t, Deps{
		Log:     slog.New(slog.DiscardHandler),
		Meters:  sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)),
		Tracers: sdktrace.NewTracerProvider(),
	})

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/groups/not-a-uuid", nil)
	router.ServeHTTP(httptest.NewRecorder(), request)

	require.Equal(t, []string{"/api/v1/groups/{group_id}"}, recordedRoutes(t, reader))
}

func TestProbesAreNotMeasured(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	router := newTestRouter(t, Deps{
		Log:      slog.New(slog.DiscardHandler),
		Database: pingerFunc(func() error { return nil }),
		Meters:   sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)),
		Tracers:  sdktrace.NewTracerProvider(),
	})

	for _, path := range []string{"/healthz", "/readyz"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	}

	require.Empty(t, recordedRoutes(t, reader))
}

func recordedRoutes(t *testing.T, reader *sdkmetric.ManualReader) []string {
	t.Helper()

	var collected metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &collected))

	var routes []string

	for _, scope := range collected.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name != "http.server.request.duration" {
				continue
			}

			for _, point := range m.Data.(metricdata.Histogram[float64]).DataPoints {
				route, _ := point.Attributes.Value("http.route")
				routes = append(routes, route.AsString())
			}
		}
	}

	return routes
}

type pingerFunc func() error

func (f pingerFunc) Ping(context.Context) error {
	return f()
}

func newTestRouter(t *testing.T, deps Deps) http.Handler {
	t.Helper()

	router, err := New(deps)
	require.NoError(t, err)

	return router
}
