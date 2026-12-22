package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/graphapi/oapi"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/logattr"
)

type eventAPI interface {
	LoginEvent(ctx context.Context, eventID string, payload oapi.LoginPayload) error
	TransferEvent(ctx context.Context, eventID string, payload oapi.TransferPayload) error
}

const meterName = "github.com/feytox/shugraph/backend/graph-admin-api/internal/service"

type scenarioRepository interface {
	GetByName(name string) (*domain.Scenario, error)
	ListNames() ([]string, error)
}

type scenarioEvent struct {
	EventID string `json:"event_id"`
	Type    string `json:"type"`
}

type preparedEvent struct {
	id   string
	send func(context.Context) error
}

type ScenarioService struct {
	eventAPI           eventAPI
	scenarioRepository scenarioRepository
	lock               *RunLock
	logger             *slog.Logger
	runs               metric.Int64Counter
	wg                 sync.WaitGroup
	ctx                context.Context
	cancel             context.CancelFunc
}

func NewScenarioService(
	eventAPI eventAPI,
	scenarioRepository scenarioRepository,
	lock *RunLock,
	logger *slog.Logger,
	meters metric.MeterProvider,
) (*ScenarioService, error) {
	runs, err := meters.Meter(meterName).Int64Counter("shugraph.scenario.runs",
		metric.WithUnit("1"),
		metric.WithDescription("Scenario runs started, by scenario"),
	)
	if err != nil {
		return nil, fmt.Errorf("create scenario metrics: %w", err)
	}

	scenarioNames, err := scenarioRepository.ListNames()
	if err != nil {
		return nil, fmt.Errorf("list scenarios: %w", err)
	}

	for _, name := range scenarioNames {
		runs.Add(context.Background(), 0, metric.WithAttributes(scenarioAttribute(name)))
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &ScenarioService{
		eventAPI:           eventAPI,
		scenarioRepository: scenarioRepository,
		lock:               lock,
		logger:             logger,
		runs:               runs,
		ctx:                ctx,
		cancel:             cancel,
	}, nil
}

func (s *ScenarioService) Run(ctx context.Context, scenarioID string, delay time.Duration) error {
	scenario, err := s.scenarioRepository.GetByName(scenarioID)
	if err != nil {
		return fmt.Errorf("get scenario %q: %w", scenarioID, err)
	}

	events, err := s.prepareEvents(scenario)
	if err != nil {
		return fmt.Errorf("prepare scenario %q: %w", scenarioID, err)
	}

	unlock, ok := s.lock.TryLock()
	if !ok {
		return domain.ErrScenarioRunning
	}

	s.runs.Add(ctx, 1, metric.WithAttributes(scenarioAttribute(scenarioID)))

	playCtx := trace.ContextWithSpanContext(s.ctx, trace.SpanContextFromContext(ctx))

	s.wg.Go(func() {
		defer unlock()

		err := s.playScenario(playCtx, events, delay)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				s.logger.InfoContext(playCtx, "scenario cancelled", slog.String("scenario", scenarioID), logattr.Error(err))
				return
			}

			s.logger.ErrorContext(playCtx, "send scenario failed", slog.String("scenario", scenarioID), logattr.Error(err))
		}
	})

	return nil
}

func (s *ScenarioService) ListNames() ([]string, error) {
	scenarioNames, err := s.scenarioRepository.ListNames()
	if err != nil {
		return nil, fmt.Errorf("scenario list: %w", err)
	}

	return scenarioNames, nil
}

func (s *ScenarioService) Stop() {
	s.cancel()
	s.wg.Wait()
}

func (s *ScenarioService) prepareEvents(scenario *domain.Scenario) ([]preparedEvent, error) {
	var events []preparedEvent

	for i, raw := range scenario.Events {
		var event scenarioEvent

		err := json.Unmarshal(raw, &event)
		if err != nil {
			return nil, fmt.Errorf("decode event %d: %w", i, err)
		}

		switch event.Type {
		case domain.EventTypeLogin:
			var loginEvent oapi.LoginPayload

			err := json.Unmarshal(raw, &loginEvent)
			if err != nil {
				return nil, fmt.Errorf("decode login event %q: %w", event.EventID, err)
			}

			send := func(ctx context.Context) error {
				return s.eventAPI.LoginEvent(ctx, event.EventID, loginEvent)
			}
			events = append(events, preparedEvent{event.EventID, send})
		case domain.EventTypeTransfer:
			var transferEvent oapi.TransferPayload

			err := json.Unmarshal(raw, &transferEvent)
			if err != nil {
				return nil, fmt.Errorf("decode transfer event %q: %w", event.EventID, err)
			}

			send := func(ctx context.Context) error {
				return s.eventAPI.TransferEvent(ctx, event.EventID, transferEvent)
			}
			events = append(events, preparedEvent{event.EventID, send})
		default:
			return nil, fmt.Errorf("unknown event %q type %q", event.EventID, event.Type)
		}
	}

	return events, nil
}

func (s *ScenarioService) playScenario(ctx context.Context, events []preparedEvent, delay time.Duration) error {
	for _, event := range events {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}

		err := event.send(ctx)
		if err != nil {
			return fmt.Errorf("send event %q: %w", event.id, err)
		}
	}

	return nil
}

func scenarioAttribute(name string) attribute.KeyValue {
	return attribute.String("scenario", name)
}
