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

func readyz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func registerHealth(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "health",
		Summary:     "Check that the process is alive",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Tags:        []string{healthTag},
	}, func(_ context.Context, _ *struct{}) (*StatusOutput, error) {
		out := &StatusOutput{}
		out.Body.Status = "ok"

		return out, nil
	})
}
