package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type chainRepository interface {
	ListPrevTransfers(ctx context.Context, query domain.ChainTransferQuery) ([]domain.ChainTransfer, error)
	ListNextTransfers(ctx context.Context, query domain.ChainTransferQuery) ([]domain.ChainTransfer, error)
	ListOpenGroups(ctx context.Context, eventIDs []string) ([]domain.OpenChainGroup, error)
}

type chainDetector struct {
	rules  domain.GroupRules
	groups groupAssemblyRepository
	chain  chainRepository
}

func (c chainDetector) AfterLogin(ctx context.Context, event domain.LoginEvent) error {
	return c.prepare(ctx, event.OccurredAt)
}

func (c chainDetector) AfterTransfer(ctx context.Context, event domain.TransferEvent) error {
	if err := c.prepare(ctx, event.OccurredAt); err != nil {
		return err
	}

	anchor := domain.ChainTransfer{
		EventID:    event.EventID,
		OccurredAt: event.OccurredAt,
		FromID:     event.FromAccountID,
		ToID:       event.ToAccountID,
		Amount:     event.Amount,
	}

	prev := func(query domain.ChainTransferQuery) ([]domain.ChainTransfer, error) {
		return c.chain.ListPrevTransfers(ctx, query)
	}

	next := func(query domain.ChainTransferQuery) ([]domain.ChainTransfer, error) {
		return c.chain.ListNextTransfers(ctx, query)
	}

	chains, err := c.rules.DetectChains(anchor, prev, next)
	if err != nil {
		return err
	}

	if len(chains) == 0 {
		return nil
	}

	openGroups, err := c.chain.ListOpenGroups(ctx, domain.ChainEventIDs(chains))
	if err != nil {
		return err
	}

	plan := domain.OpenChainGroups(openGroups).Plan(event.EventID, chains)

	for _, ext := range plan.Extend {
		if err := c.saveChain(ctx, event.OccurredAt, ext.Chain, openGroup{id: ext.GroupID, found: true}); err != nil {
			return fmt.Errorf("extend chain group %s: %w", ext.GroupID, err)
		}
	}

	for _, chain := range plan.Create {
		if err := c.saveChain(ctx, event.OccurredAt, chain, openGroup{}); err != nil {
			return fmt.Errorf("create chain group: %w", err)
		}
	}

	return nil
}

func (c chainDetector) prepare(ctx context.Context, eventAt time.Time) error {
	return lockAndFreezeStale(ctx, c.groups, domain.GroupSchemeChain, eventAt.Add(-c.rules.Window))
}

func (c chainDetector) saveChain(ctx context.Context, eventAt time.Time, chain domain.Chain, open openGroup) error {
	_, err := groupAssembly{
		scheme:   domain.GroupSchemeChain,
		eventAt:  eventAt,
		evidence: chain.Evidence(),
		open:     open,
		score:    c.scoreChain(chain.Features()),
	}.save(ctx, c.groups)

	return err
}

func (c chainDetector) scoreChain(features domain.ChainFeatures) groupScore {
	return func(_ context.Context, _ uuid.UUID, stats domain.GroupStats) (domain.Risk, domain.SchemeFeatures, error) {
		return c.rules.Risk.ScoreChain(stats, features), domain.SchemeFeatures{Chain: &features}, nil
	}
}
