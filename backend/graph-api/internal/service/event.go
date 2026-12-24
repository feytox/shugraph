package service

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/metric"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type eventRepository interface {
	SaveLogin(ctx context.Context, event domain.LoginEvent) (created bool, err error)
	SaveTransfer(ctx context.Context, event domain.TransferEvent) (created bool, err error)
}

type schemeDetector interface {
	Scheme() domain.GroupScheme
	AfterLogin(ctx context.Context, event domain.LoginEvent) error
	AfterTransfer(ctx context.Context, event domain.TransferEvent) error
}

type EventRepositories struct {
	Events    eventRepository
	Groups    groupAssemblyRepository
	Farms     farmRepository
	Addresses addressRepository
	Rings     ringRepository
	Chains    chainRepository
}

type EventService struct {
	transactor Transactor[EventRepositories]
	rules      domain.GroupRules
	metrics    assemblyMetrics
}

func NewEventService(
	transactor Transactor[EventRepositories],
	rules domain.GroupRules,
	meters metric.MeterProvider,
) (*EventService, error) {
	metrics, err := newAssemblyMetrics(meters)
	if err != nil {
		return nil, fmt.Errorf("create assembly metrics: %w", err)
	}

	return &EventService{transactor: transactor, rules: rules, metrics: metrics}, nil
}

type incomingEvent struct {
	id         string
	eventType  domain.EventType
	occurredAt time.Time
	save       func(EventRepositories) (created bool, err error)
	detect     func(schemeDetector) error
}

func (s *EventService) AcceptLogin(ctx context.Context, event domain.LoginEvent) (created bool, err error) {
	return s.accept(ctx, incomingEvent{
		id:         event.EventID,
		eventType:  domain.EventTypeLogin,
		occurredAt: event.OccurredAt,
		save:       func(r EventRepositories) (bool, error) { return r.Events.SaveLogin(ctx, event) },
		detect:     func(d schemeDetector) error { return d.AfterLogin(ctx, event) },
	})
}

func (s *EventService) AcceptTransfer(ctx context.Context, event domain.TransferEvent) (created bool, err error) {
	if event.FromAccountID == event.ToAccountID {
		return false, domain.ErrSameAccounts
	}

	return s.accept(ctx, incomingEvent{
		id:         event.EventID,
		eventType:  domain.EventTypeTransfer,
		occurredAt: event.OccurredAt,
		save:       func(r EventRepositories) (bool, error) { return r.Events.SaveTransfer(ctx, event) },
		detect:     func(d schemeDetector) error { return d.AfterTransfer(ctx, event) },
	})
}

func (s *EventService) accept(ctx context.Context, event incomingEvent) (created bool, err error) {
	var report assemblyReport

	err = s.transactor(ctx, func(r EventRepositories) error {
		if err := r.Groups.LockIngestionShared(ctx); err != nil {
			return fmt.Errorf("lock ingestion before %s %s: %w", event.eventType, event.id, err)
		}

		created, err = event.save(r)
		if err != nil {
			return fmt.Errorf("save %s %s: %w", event.eventType, event.id, err)
		}

		if !created {
			return nil
		}

		report, err = s.assemble(ctx, r, event)
		if err != nil {
			return fmt.Errorf("assemble groups after %s %s: %w", event.eventType, event.id, err)
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	s.metrics.record(ctx, event.eventType, report)

	return created, nil
}

func (s *EventService) assemble(ctx context.Context, r EventRepositories, event incomingEvent) (assemblyReport, error) {
	tracker := &createdGroupsTracker{groupAssemblyRepository: r.Groups}
	r.Groups = tracker
	staleBefore := event.occurredAt.Add(-s.rules.Window)

	var timings []schemeTiming

	for _, detector := range s.detectors(r) {
		scheme := detector.Scheme()

		if err := lockAndFreezeStale(ctx, r.Groups, scheme, staleBefore); err != nil {
			return assemblyReport{}, err
		}

		started := time.Now()

		if err := event.detect(detector); err != nil {
			return assemblyReport{}, err
		}

		timings = append(timings, schemeTiming{scheme: scheme, duration: time.Since(started)})
	}

	return assemblyReport{createdGroups: tracker.created, timings: timings}, nil
}

func (s *EventService) detectors(r EventRepositories) []schemeDetector {
	return []schemeDetector{
		farmDetector{rules: s.rules, groups: r.Groups, farms: r.Farms},
		addressDetector{rules: s.rules, groups: r.Groups, addresses: r.Addresses},
		ringDetector{rules: s.rules, groups: r.Groups, rings: r.Rings},
		chainDetector{rules: s.rules, groups: r.Groups, chain: r.Chains},
	}
}
