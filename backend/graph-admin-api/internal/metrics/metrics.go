package metrics

import (
	"context"
	"strconv"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var (
	current         atomic.Pointer[Metrics]
	durationBuckets = []float64{.005, .01, .025, .05, .075, .1, .25, .5, .75, 1, 2.5, 5, 7.5, 10}
)

type Metrics struct {
	httpRequests        metric.Int64Counter
	httpRequestDuration metric.Float64Histogram
}

func New(meter metric.Meter) *Metrics {
	httpRequests, _ := meter.Int64Counter("shugraph.http.requests",
		metric.WithDescription("HTTP requests handled by the service"))
	httpRequestDuration, _ := meter.Float64Histogram("shugraph.http.request.duration",
		metric.WithDescription("HTTP request duration by route"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(durationBuckets...))

	return &Metrics{
		httpRequests:        httpRequests,
		httpRequestDuration: httpRequestDuration,
	}
}

func SetDefault(m *Metrics) {
	current.Store(m)
}

func Default() *Metrics {
	return current.Load()
}

func (m *Metrics) ObserveHTTP(ctx context.Context, method, route string, status int, duration time.Duration) {
	if m == nil {
		return
	}

	baseAttrs := []attribute.KeyValue{
		attribute.String("method", method),
		attribute.String("route", route),
	}
	statusAttrs := append(append([]attribute.KeyValue{}, baseAttrs...),
		attribute.String("status", strconv.Itoa(status)))

	m.httpRequests.Add(ctx, 1, metric.WithAttributes(statusAttrs...))
	m.httpRequestDuration.Record(ctx, duration.Seconds(), metric.WithAttributes(baseAttrs...))
}
