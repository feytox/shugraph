package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

const adminDataTag = "AdminData"

type DataService interface {
	Cleanup(ctx context.Context, period domain.CleanupPeriod) (domain.DataCleanupResult, error)
	Reset(ctx context.Context) (domain.DataCleanupResult, error)
}

type CleanupDataInput struct {
	Body struct {
		From *time.Time `json:"from,omitempty" doc:"Начало периода (UTC, включительно)"`
		To   *time.Time `json:"to,omitempty" doc:"Конец периода (UTC, включительно)"`
	}
}

type DataCleanupOutput struct {
	Body struct {
		DeletedGroups int64 `json:"deleted_groups"`
		DeletedEvents int64 `json:"deleted_events"`
	}
}

type dataHandlers struct {
	data DataService
	log  *slog.Logger
}

func registerAdminData(api huma.API, h *dataHandlers) {
	huma.Register(api, huma.Operation{
		OperationID:   "cleanup-data",
		Summary:       "Cleanup investigation data for a period",
		Method:        http.MethodPost,
		Path:          "/api/v1/admin/data/cleanup",
		Tags:          []string{adminDataTag},
		DefaultStatus: http.StatusOK,
		Errors:        []int{http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusInternalServerError},
	}, h.cleanup)

	huma.Register(api, huma.Operation{
		OperationID:   "reset-data",
		Summary:       "Reset all investigation and graph data",
		Method:        http.MethodPost,
		Path:          "/api/v1/admin/data/reset",
		Tags:          []string{adminDataTag},
		DefaultStatus: http.StatusOK,
		Errors:        []int{http.StatusInternalServerError},
	}, h.reset)
}

func (h *dataHandlers) cleanup(ctx context.Context, in *CleanupDataInput) (*DataCleanupOutput, error) {
	result, err := h.data.Cleanup(ctx, domain.CleanupPeriod{
		From: in.Body.From,
		To:   in.Body.To,
	})
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCleanupPeriod) {
			return nil, huma.Error422UnprocessableEntity(err.Error())
		}

		return nil, problem(ctx, h.log, err)
	}

	return toDataCleanupOutput(result), nil
}

func (h *dataHandlers) reset(ctx context.Context, _ *struct{}) (*DataCleanupOutput, error) {
	result, err := h.data.Reset(ctx)
	if err != nil {
		return nil, problem(ctx, h.log, err)
	}

	return toDataCleanupOutput(result), nil
}

func toDataCleanupOutput(result domain.DataCleanupResult) *DataCleanupOutput {
	out := &DataCleanupOutput{}
	out.Body.DeletedGroups = result.DeletedGroups
	out.Body.DeletedEvents = result.DeletedEvents

	return out
}
