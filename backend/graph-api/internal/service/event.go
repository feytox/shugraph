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

func (s *EventService) AcceptLogin(ctx context.Context, event domain.LoginEvent) (created bool, err error) {
	return s.accept(ctx, "login "+event.EventID,
		func(r EventRepositories) (bool, error) { return r.Events.SaveLogin(ctx, event) },
		func(d schemeDetector) error { return d.AfterLogin(ctx, event) },
	)
}

func (s *EventService) AcceptTransfer(ctx context.Context, event domain.TransferEvent) (created bool, err error) {
	if event.FromAccountID == event.ToAccountID {
		return false, domain.ErrSameAccounts
	}

	return s.accept(ctx, "transfer "+event.EventID,
		func(r EventRepositories) (bool, error) { return r.Events.SaveTransfer(ctx, event) },
		func(d schemeDetector) error { return d.AfterTransfer(ctx, event) },
	)
}

func (s *EventService) accept(
	ctx context.Context,
	eventName string,
	save func(EventRepositories) (bool, error),
	detect func(schemeDetector) error,
) (created bool, err error) {
	var report assemblyReport

	err = s.transactor(ctx, func(r EventRepositories) error {
		if err := r.Groups.LockIngestionShared(ctx); err != nil {
			return fmt.Errorf("lock ingestion before %s: %w", eventName, err)
		}

		created, err = save(r)
		if err != nil {
			return fmt.Errorf("save %s: %w", eventName, err)
		}

		if !created {
			return nil
		}

		report, err = s.assemble(r, detect)
		if err != nil {
			return fmt.Errorf("assemble groups after %s: %w", eventName, err)
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	s.metrics.record(ctx, report)

	return created, nil
}

func (s *EventService) assemble(r EventRepositories, detect func(schemeDetector) error) (assemblyReport, error) {
	tracker := &createdGroupsTracker{groupAssemblyRepository: r.Groups}
	r.Groups = tracker

	var timings []schemeTiming

	for _, scheme := range s.detectors(r) {
		started := time.Now()

		if err := detect(scheme.detector); err != nil {
			return assemblyReport{}, err
		}

		timings = append(timings, schemeTiming{scheme: scheme.scheme, duration: time.Since(started)})
	}

	return assemblyReport{createdGroups: tracker.created, timings: timings}, nil
}

type schemeDetectorOf struct {
	scheme   domain.GroupScheme
	detector schemeDetector
}

func (s *EventService) detectors(r EventRepositories) []schemeDetectorOf {
	return []schemeDetectorOf{
		{domain.GroupSchemeFarm, farmDetector{rules: s.rules, groups: r.Groups, farms: r.Farms}},
		{domain.GroupSchemeAddress, addressDetector{rules: s.rules, groups: r.Groups, addresses: r.Addresses}},
		{domain.GroupSchemeRing, ringDetector{rules: s.rules, groups: r.Groups, rings: r.Rings}},
		{domain.GroupSchemeChain, chainDetector{rules: s.rules, groups: r.Groups, chain: r.Chains}},
	}
}
