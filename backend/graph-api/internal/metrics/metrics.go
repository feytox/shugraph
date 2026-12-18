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
	httpRequests          metric.Int64Counter
	httpRequestDuration   metric.Float64Histogram
	eventsAccepted        metric.Int64Counter
	groupsFound           metric.Int64Counter
	groupDecisions        metric.Int64Counter
	groupAssemblyDuration metric.Float64Histogram
}

func New(meter metric.Meter) *Metrics {
	httpRequests, _ := meter.Int64Counter("shugraph.http.requests",
		metric.WithDescription("HTTP requests handled by the service"))
	httpRequestDuration, _ := meter.Float64Histogram("shugraph.http.request.duration",
		metric.WithDescription("HTTP request duration by route"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(durationBuckets...))
	eventsAccepted, _ := meter.Int64Counter("shugraph.events.accepted",
		metric.WithDescription("New events accepted by the service"))
	groupsFound, _ := meter.Int64Counter("shugraph.groups.found",
		metric.WithDescription("New suspicious groups found by scheme"))
	groupDecisions, _ := meter.Int64Counter("shugraph.group.decisions",
		metric.WithDescription("Analyst decisions made on groups"))
	groupAssemblyDuration, _ := meter.Float64Histogram("shugraph.group.assembly.duration",
		metric.WithDescription("Time spent assembling groups by scheme"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(durationBuckets...))

	return &Metrics{
		httpRequests:          httpRequests,
		httpRequestDuration:   httpRequestDuration,
		eventsAccepted:        eventsAccepted,
		groupsFound:           groupsFound,
		groupDecisions:        groupDecisions,
		groupAssemblyDuration: groupAssemblyDuration,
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

func (m *Metrics) EventAccepted(ctx context.Context, eventType string) {
	if m == nil {
		return
	}

	m.eventsAccepted.Add(ctx, 1, metric.WithAttributes(attribute.String("event_type", eventType)))
}

func (m *Metrics) GroupFound(ctx context.Context, scheme string) {
	if m == nil {
		return
	}

	m.groupsFound.Add(ctx, 1, metric.WithAttributes(attribute.String("scheme", scheme)))
}

func (m *Metrics) GroupDecision(ctx context.Context, scheme, decision string) {
	if m == nil {
		return
	}

	m.groupDecisions.Add(ctx, 1, metric.WithAttributes(
		attribute.String("scheme", scheme),
		attribute.String("decision", decision),
	))
}

func (m *Metrics) GroupAssemblyDuration(ctx context.Context, scheme string, duration time.Duration) {
	if m == nil {
		return
	}

	m.groupAssemblyDuration.Record(ctx, duration.Seconds(), metric.WithAttributes(
		attribute.String("scheme", scheme),
	))
}
