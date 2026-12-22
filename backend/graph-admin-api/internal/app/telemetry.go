package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/config"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/logattr"
)

const supportedOTLPProtocol = "http/protobuf"

type telemetry struct {
	meters   metric.MeterProvider
	tracers  trace.TracerProvider
	shutdown func(context.Context) error
}

func newTelemetry(ctx context.Context, cfg config.Telemetry, log *slog.Logger, version string) (telemetry, error) {
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		log.Error("telemetry export failed", logattr.Error(err))
	}))

	service := resource.NewWithAttributes(semconv.SchemaURL,
		semconv.ServiceName(cfg.Service.Name),
		semconv.ServiceVersion(version),
		semconv.DeploymentEnvironmentNameKey.String(cfg.Service.Environment),
	)
	tracers := sdktrace.NewTracerProvider(sdktrace.WithResource(service))

	if !cfg.OTLP.Enabled() {
		return telemetry{meters: noop.NewMeterProvider(), tracers: tracers, shutdown: tracers.Shutdown}, nil
	}

	exporter, err := newMetricExporter(ctx, cfg.OTLP)
	if err != nil {
		return telemetry{}, errors.Join(err, tracers.Shutdown(ctx))
	}

	meters := sdkmetric.NewMeterProvider(sdkmetric.WithResource(service), sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter)))

	return telemetry{
		meters:  meters,
		tracers: tracers,
		shutdown: func(ctx context.Context) error {
			return errors.Join(meters.Shutdown(ctx), tracers.Shutdown(ctx))
		},
	}, nil
}

func newMetricExporter(ctx context.Context, otlp config.OTLP) (sdkmetric.Exporter, error) {
	if protocol := otlp.EffectiveMetricsProtocol(); protocol != supportedOTLPProtocol {
		return nil, fmt.Errorf("unsupported OTLP protocol %q, only %q is supported", protocol, supportedOTLPProtocol)
	}

	exporter, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithTemporalitySelector(sdkmetric.CumulativeTemporalitySelector))
	if err != nil {
		return nil, fmt.Errorf("create metric exporter: %w", err)
	}

	return exporter, nil
}
