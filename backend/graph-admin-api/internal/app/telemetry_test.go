package app

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/config"
)

func TestTelemetryRejectsUnsupportedProtocol(t *testing.T) {
	cases := map[string]config.OTLP{
		"shared protocol":  {Endpoint: "http://collector:4318", Protocol: "grpc"},
		"metrics protocol": {Endpoint: "http://collector:4318", Protocol: supportedOTLPProtocol, MetricsProtocol: "grpc"},
	}

	for name, otlp := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := newTelemetry(t.Context(), config.Telemetry{OTLP: otlp}, slog.New(slog.DiscardHandler), "test")

			assert.ErrorContains(t, err, `"grpc"`)
		})
	}
}

func TestTelemetryExportsToMetricsEndpoint(t *testing.T) {
	exportedTo := make(chan string, 1)
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		exportedTo <- r.URL.Path
	}))
	t.Cleanup(collector.Close)

	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", collector.URL+"/custom/metrics")

	cfg, err := config.Load[config.Telemetry]()
	require.NoError(t, err)

	telemetry, err := newTelemetry(t.Context(), cfg, slog.New(slog.DiscardHandler), "test")
	require.NoError(t, err)

	counter, err := telemetry.meters.Meter("test").Int64Counter("test.counter")
	require.NoError(t, err)
	counter.Add(t.Context(), 1)

	require.NoError(t, telemetry.shutdown(t.Context()))

	select {
	case path := <-exportedTo:
		assert.Equal(t, "/custom/metrics", path)
	default:
		require.FailNow(t, "metrics were not exported")
	}
}

func TestMetricExporterIgnoresDeltaPreference(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE", "delta")

	exporter, err := newMetricExporter(t.Context(), config.OTLP{Protocol: supportedOTLPProtocol})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, exporter.Shutdown(context.Background())) })

	assert.Equal(t, metricdata.CumulativeTemporality, exporter.Temporality(sdkmetric.InstrumentKindCounter))
	assert.Equal(t, metricdata.CumulativeTemporality, exporter.Temporality(sdkmetric.InstrumentKindHistogram))
}
