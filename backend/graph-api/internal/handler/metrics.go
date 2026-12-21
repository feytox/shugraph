package handler

import (
	"context"
	"errors"
	"net/http"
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

func (m eventMetrics) record(ctx context.Context, eventType domain.EventType, created bool, err error) {
	status, counted := acceptanceStatus(created, err)
	if !counted {
		return
	}

	m.accepted.Add(ctx, 1, metric.WithAttributes(acceptanceAttributes(eventType, status)...))
}

func acceptanceAttributes(eventType domain.EventType, status int) []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("event_type", string(eventType)), attribute.String("result", strconv.Itoa(status))}
}

func acceptanceStatus(created bool, err error) (status int, counted bool) {
	switch {
	case err == nil && created:
		return http.StatusCreated, true
	case err == nil:
		return http.StatusNoContent, true
	case errors.Is(err, domain.ErrEventConflict):
		return http.StatusConflict, true
	default:
		return 0, false
	}
}
