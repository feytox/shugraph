package service

import (
	"context"
	"fmt"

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
			if err := detector.AfterLogin(ctx, event); err != nil {
				return fmt.Errorf("assemble groups after login %s: %w", event.EventID, err)
			}
		}

		return nil
	})
	if err != nil {
		return false, err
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
			if err := detector.AfterTransfer(ctx, event); err != nil {
				return fmt.Errorf("assemble groups after transfer %s: %w", event.EventID, err)
			}
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	return created, nil
}

func (s *EventService) detectors(r EventRepositories) []schemeDetector {
	return []schemeDetector{
		farmDetector{rules: s.rules, groups: r.Groups, farms: r.Farms},
		addressDetector{rules: s.rules, groups: r.Groups, addresses: r.Addresses},
		ringDetector{rules: s.rules, groups: r.Groups, rings: r.Rings},
		chainDetector{rules: s.rules, groups: r.Groups, chain: r.Chains},
	}
}
