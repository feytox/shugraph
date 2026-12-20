package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

const (
	healthTag = "Health"
)

type StatusOutput struct {
	Body struct {
		Status string `json:"status" example:"ok"`
	}
}

func registerHealth(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "health",
		Summary:     "Check that the process is alive",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Tags:        []string{healthTag},
	}, func(_ context.Context, _ *struct{}) (*StatusOutput, error) {
		return statusOK(), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "ready",
		Summary:     "Check that the service can handle requests",
		Method:      http.MethodGet,
		Path:        "/readyz",
		Tags:        []string{healthTag},
	}, func(_ context.Context, _ *struct{}) (*StatusOutput, error) {
		return statusOK(), nil
	})
}

func statusOK() *StatusOutput {
	out := &StatusOutput{}
	out.Body.Status = "ok"

	return out
}
