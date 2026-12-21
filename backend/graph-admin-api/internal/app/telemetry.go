package app

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/config"
)

type telemetry struct {
	meters   metric.MeterProvider
	tracers  trace.TracerProvider
	shutdown func(context.Context) error
}

func newTelemetry(ctx context.Context, cfg config.Telemetry, version string) (telemetry, error) {
	service := resource.NewWithAttributes(semconv.SchemaURL,
		semconv.ServiceName(cfg.Service.Name),
		semconv.ServiceVersion(version),
		semconv.DeploymentEnvironmentNameKey.String(cfg.Service.Environment),
	)
	tracers := sdktrace.NewTracerProvider(sdktrace.WithResource(service))

	if cfg.OTLPEndpoint == "" {
		return telemetry{meters: noop.NewMeterProvider(), tracers: tracers, shutdown: tracers.Shutdown}, nil
	}

	exporter, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return telemetry{}, fmt.Errorf("create metric exporter: %w", err)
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
