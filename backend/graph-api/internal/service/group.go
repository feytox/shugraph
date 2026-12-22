package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/metric"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type groupAssemblyLocker interface {
	LockAssembly(ctx context.Context, scheme domain.GroupScheme) error
}

type groupRepository interface {
	List(ctx context.Context, filter domain.GroupFilter) ([]domain.Group, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Group, error)
	ListMembers(ctx context.Context, groupID uuid.UUID) ([]domain.Account, error)
	ListLogins(ctx context.Context, groupID uuid.UUID) ([]domain.LoginEvent, error)
	ListTransfers(ctx context.Context, groupID uuid.UUID) ([]domain.TransferEvent, error)
	UpdateGroupSolution(ctx context.Context, groupID uuid.UUID, solution domain.GroupSolution) (domain.Group, error)
}

type GroupSolutionRepositories struct {
	GroupAssemblyLocker groupAssemblyLocker
	Groups              groupRepository
}

type GroupRepositories struct {
	Groups groupRepository
}

type GroupPage struct {
	Groups []domain.Group
	Next   *domain.GroupCursor
}

type GroupDetails struct {
	Group     domain.Group
	Members   []domain.Account
	Logins    []domain.LoginEvent
	Transfers []domain.TransferEvent
}

type GroupService struct {
	groups     groupRepository
	snapshot   Transactor[GroupRepositories]
	transactor Transactor[GroupSolutionRepositories]
	metrics    decisionMetrics
}

func NewGroupService(
	groups groupRepository,
	snapshot Transactor[GroupRepositories],
	transactor Transactor[GroupSolutionRepositories],
	meters metric.MeterProvider,
) (*GroupService, error) {
	metrics, err := newDecisionMetrics(meters)
	if err != nil {
		return nil, fmt.Errorf("create decision metrics: %w", err)
	}

	return &GroupService{groups: groups, snapshot: snapshot, transactor: transactor, metrics: metrics}, nil
}

func (s *GroupService) List(ctx context.Context, filter domain.GroupFilter) (GroupPage, error) {
	limit := filter.Limit
	if limit <= 0 {
		return GroupPage{}, fmt.Errorf("list groups: limit must be positive, got %d", limit)
	}

	filter.Limit++

	groups, err := s.groups.List(ctx, filter)
	if err != nil {
		return GroupPage{}, err
	}

	if len(groups) <= limit {
		return GroupPage{Groups: groups}, nil
	}

	groups = groups[:limit]
	next := groups[limit-1].Cursor()

	return GroupPage{Groups: groups, Next: &next}, nil
}

func (s *GroupService) Get(ctx context.Context, id uuid.UUID) (GroupDetails, error) {
	var details GroupDetails

	err := s.snapshot(ctx, func(r GroupRepositories) error {
		var err error

		if details.Group, err = r.Groups.Get(ctx, id); err != nil {
			return err
		}

		if details.Members, err = r.Groups.ListMembers(ctx, id); err != nil {
			return err
		}

		if details.Logins, err = r.Groups.ListLogins(ctx, id); err != nil {
			return err
		}

		details.Transfers, err = r.Groups.ListTransfers(ctx, id)

		return err
	})
	if err != nil {
		return GroupDetails{}, fmt.Errorf("get group %s: %w", id, err)
	}

	return details, nil
}

func (s *GroupService) Resolve(ctx context.Context, id uuid.UUID, solution domain.GroupSolution) (domain.Group, error) {
	var resolvedGroup domain.Group

	if err := s.transactor(ctx, func(r GroupSolutionRepositories) error {
		group, err := r.Groups.Get(ctx, id)
		if err != nil {
			return err
		}

		if err := r.GroupAssemblyLocker.LockAssembly(ctx, group.Scheme); err != nil {
			return err
		}

		group, err = r.Groups.Get(ctx, id)
		if err != nil {
			return err
		}

		if group.Status != domain.GroupStatusNew {
			return domain.ErrGroupResolved
		}

		resolvedGroup, err = r.Groups.UpdateGroupSolution(ctx, id, solution)

		return err
	}); err != nil {
		return domain.Group{}, fmt.Errorf("resolve group %s: %w", id, err)
	}

	s.metrics.record(ctx, resolvedGroup)

	return resolvedGroup, nil
}
