package handler

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestRequestMetricsUseRoutePattern(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	router := New(Deps{
		Scenarios: scenarioServiceMock{run: func(string, time.Duration) error { return nil }},
		Log:       slog.New(slog.DiscardHandler),
		Meters:    sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)),
		Tracers:   sdktrace.NewTracerProvider(),
	})

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/admin-api/v1/scenarios/device_farm/run?delay_s=0", nil)
	router.ServeHTTP(httptest.NewRecorder(), request)

	require.Equal(t, []string{"/admin-api/v1/scenarios/{scenario_id}/run"}, recordedRoutes(t, reader))
}

func TestProbesAreNotMeasured(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	router := New(Deps{
		Log:     slog.New(slog.DiscardHandler),
		Meters:  sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)),
		Tracers: sdktrace.NewTracerProvider(),
	})

	for path := range quietPaths {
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
