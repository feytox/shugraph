package service

import (
	"context"
	"fmt"
	"time"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-api/internal/metrics"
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
}

type EventService struct {
	transactor Transactor[EventRepositories]
	rules      domain.GroupRules
}

func NewEventService(transactor Transactor[EventRepositories], rules domain.GroupRules) *EventService {
	return &EventService{transactor: transactor, rules: rules}
}

func (s *EventService) AcceptLogin(ctx context.Context, event domain.LoginEvent) (created bool, err error) {
	err = s.transactor(ctx, func(r EventRepositories) error {
		if err := r.Groups.LockIngestionShared(ctx); err != nil {
			return fmt.Errorf("lock ingestion before login %s: %w", event.EventID, err)
		}

		created, err = r.Events.SaveLogin(ctx, event)
		if err != nil {
			return fmt.Errorf("save login %s: %w", event.EventID, err)
		}

		if !created {
			return nil
		}

		for _, detector := range s.detectors(r) {
			err := observeAssembly(ctx, detector.scheme, func() error {
				return detector.detector.AfterLogin(ctx, event)
			})
			if err != nil {
				return fmt.Errorf("assemble groups after login %s: %w", event.EventID, err)
			}
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	if created {
		metrics.Default().EventAccepted(ctx, string(domain.EventTypeLogin))
	}

	return created, nil
}

func (s *EventService) AcceptTransfer(ctx context.Context, event domain.TransferEvent) (created bool, err error) {
	if event.FromAccountID == event.ToAccountID {
		return false, domain.ErrSameAccounts
	}

	err = s.transactor(ctx, func(r EventRepositories) error {
		if err := r.Groups.LockIngestionShared(ctx); err != nil {
			return fmt.Errorf("lock ingestion before transfer %s: %w", event.EventID, err)
		}

		created, err = r.Events.SaveTransfer(ctx, event)
		if err != nil {
			return fmt.Errorf("save transfer %s: %w", event.EventID, err)
		}

		if !created {
			return nil
		}

		for _, detector := range s.detectors(r) {
			err := observeAssembly(ctx, detector.scheme, func() error {
				return detector.detector.AfterTransfer(ctx, event)
			})
			if err != nil {
				return fmt.Errorf("assemble groups after transfer %s: %w", event.EventID, err)
			}
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	if created {
		metrics.Default().EventAccepted(ctx, string(domain.EventTypeTransfer))
	}

	return created, nil
}

type namedDetector struct {
	scheme   domain.GroupScheme
	detector schemeDetector
}

func (s *EventService) detectors(r EventRepositories) []namedDetector {
	return []namedDetector{
		{
			scheme:   domain.GroupSchemeFarm,
			detector: farmDetector{rules: s.rules, groups: r.Groups, farms: r.Farms},
		},
		{
			scheme:   domain.GroupSchemeAddress,
			detector: addressDetector{rules: s.rules, groups: r.Groups, addresses: r.Addresses},
		},
	}
}

func observeAssembly(ctx context.Context, scheme domain.GroupScheme, fn func() error) error {
	started := time.Now()
	err := fn()

	metrics.Default().GroupAssemblyDuration(ctx, string(scheme), time.Since(started))

	return err
}
