package app

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"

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

func TestTelemetryExportsWithMetricsEndpointOnly(t *testing.T) {
	otlp := config.OTLP{MetricsEndpoint: "http://collector:4318/v1/metrics", Protocol: supportedOTLPProtocol}

	telemetry, err := newTelemetry(t.Context(), config.Telemetry{OTLP: otlp}, slog.New(slog.DiscardHandler), "test")
	require.NoError(t, err)

	assert.IsType(t, &sdkmetric.MeterProvider{}, telemetry.meters)
}
