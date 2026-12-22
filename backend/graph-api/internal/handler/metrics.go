package handler

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

const meterName = "github.com/feytox/shugraph/backend/graph-api/internal/handler"

var (
	countedEventTypes  = []domain.EventType{domain.EventTypeLogin, domain.EventTypeTransfer}
	acceptanceStatuses = []int{http.StatusCreated, http.StatusNoContent, http.StatusConflict}
)

type eventMetrics struct {
	accepted metric.Int64Counter
}

func newEventMetrics(meters metric.MeterProvider) (eventMetrics, error) {
	accepted, err := meters.Meter(meterName).Int64Counter("shugraph.events.accepted",
		metric.WithUnit("1"),
		metric.WithDescription("Events received, by type and result: 201 new, 204 repeated, 409 conflicting"),
	)
	if err != nil {
		return eventMetrics{}, err
	}

	for _, eventType := range countedEventTypes {
		for _, status := range acceptanceStatuses {
			accepted.Add(context.Background(), 0, metric.WithAttributes(acceptanceAttributes(eventType, status)...))
		}
	}

	return eventMetrics{accepted: accepted}, nil
}

func (m eventMetrics) record(ctx context.Context, eventType domain.EventType, status int) {
	if !slices.Contains(acceptanceStatuses, status) {
		return
	}

	m.accepted.Add(ctx, 1, metric.WithAttributes(acceptanceAttributes(eventType, status)...))
}

func acceptanceAttributes(eventType domain.EventType, status int) []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("event_type", string(eventType)), attribute.String("result", strconv.Itoa(status))}
}
