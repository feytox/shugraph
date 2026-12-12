package graphapi

import (
	"context"
	"fmt"
	"net/http"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/graphapi/oapi"
)

func (c *Client) CleanupData(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error) {
	resp, err := c.api.CleanupDataWithResponse(ctx, oapi.CleanupDataJSONRequestBody{
		From: period.From,
		To:   period.To,
	})
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("%w: %w", domain.ErrGraphAPIUnavailable, err)
	}

	if resp.StatusCode() == http.StatusUnprocessableEntity {
		return domain.DataCleanupResult{}, validationError(resp.ApplicationproblemJSON422)
	}

	if resp.JSON200 == nil {
		return domain.DataCleanupResult{}, fmt.Errorf("%w: unexpected status %d", domain.ErrGraphAPIUnavailable, resp.StatusCode())
	}

	return toDataCleanupResult(resp.JSON200), nil
}

func (c *Client) ResetData(ctx context.Context) (domain.DataCleanupResult, error) {
	resp, err := c.api.ResetDataWithResponse(ctx)
	if err != nil {
		return domain.DataCleanupResult{}, fmt.Errorf("%w: %w", domain.ErrGraphAPIUnavailable, err)
	}

	if resp.JSON200 == nil {
		return domain.DataCleanupResult{}, fmt.Errorf("%w: unexpected status %d", domain.ErrGraphAPIUnavailable, resp.StatusCode())
	}

	return toDataCleanupResult(resp.JSON200), nil
}

func validationError(problem *oapi.ErrorModel) error {
	var detail string
	if problem != nil && problem.Detail != nil {
		detail = *problem.Detail
	}

	return domain.GraphAPIValidationError{Detail: detail}
}

func toDataCleanupResult(body *oapi.DataCleanupOutputBody) domain.DataCleanupResult {
	return domain.DataCleanupResult{
		DeletedGroups: body.DeletedGroups,
		DeletedEvents: body.DeletedEvents,
	}
}
