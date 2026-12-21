package service

import (
	"context"
	"errors"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

const meterName = "github.com/feytox/shugraph/backend/graph-api/internal/service"

var assemblyDurationBucketsSeconds = []float64{0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10}

type assemblyMetrics struct {
	groupsFound metric.Int64Counter
	duration    metric.Float64Histogram
}

func newAssemblyMetrics(meters metric.MeterProvider) (assemblyMetrics, error) {
	meter := meters.Meter(meterName)

	groupsFound, errFound := meter.Int64Counter("shugraph.groups.found",
		metric.WithUnit("1"),
		metric.WithDescription("Suspicious groups created, by scheme"),
	)
	duration, errDuration := meter.Float64Histogram("shugraph.group.assembly.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Time one scheme detector spends on an accepted event"),
		metric.WithExplicitBucketBoundaries(assemblyDurationBucketsSeconds...),
	)

	return assemblyMetrics{groupsFound: groupsFound, duration: duration}, errors.Join(errFound, errDuration)
}

type assemblyReport struct {
	createdGroups []domain.GroupScheme
	timings       []schemeTiming
}

type schemeTiming struct {
	scheme   domain.GroupScheme
	duration time.Duration
}

func (m assemblyMetrics) record(ctx context.Context, report assemblyReport) {
	for _, scheme := range report.createdGroups {
		m.groupsFound.Add(ctx, 1, metric.WithAttributes(schemeAttribute(scheme)))
	}

	for _, timing := range report.timings {
		m.duration.Record(ctx, timing.duration.Seconds(), metric.WithAttributes(schemeAttribute(timing.scheme)))
	}
}

type decisionMetrics struct {
	decisions metric.Int64Counter
}

func newDecisionMetrics(meters metric.MeterProvider) (decisionMetrics, error) {
	decisions, err := meters.Meter(meterName).Int64Counter("shugraph.group.decisions",
		metric.WithUnit("1"),
		metric.WithDescription("Analyst decisions on groups, by scheme and decision"),
	)

	return decisionMetrics{decisions: decisions}, err
}

func (m decisionMetrics) record(ctx context.Context, group domain.Group) {
	m.decisions.Add(ctx, 1, metric.WithAttributes(
		schemeAttribute(group.Scheme),
		attribute.String("decision", string(group.Status)),
	))
}

func schemeAttribute(scheme domain.GroupScheme) attribute.KeyValue {
	return attribute.String("scheme", string(scheme))
}

type createdGroupsTracker struct {
	groupAssemblyRepository
	created []domain.GroupScheme
}

func (t *createdGroupsTracker) Create(ctx context.Context, group domain.Group) error {
	if err := t.groupAssemblyRepository.Create(ctx, group); err != nil {
		return err
	}

	t.created = append(t.created, group.Scheme)

	return nil
}
