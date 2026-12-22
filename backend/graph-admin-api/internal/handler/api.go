package handler

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const (
	apiTitle   = "Graph Admin API"
	apiVersion = "1.0.0"
)

type Deps struct {
	Scenarios ScenarioService
	Data      DataService
	Log       *slog.Logger
	Meters    metric.MeterProvider
	Tracers   trace.TracerProvider
}

func New(deps Deps) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID, instrument(deps), accessLog(deps.Log), recoverPanics(deps.Log))
	registerAPI(router, deps)

	return router
}

func instrument(deps Deps) func(http.Handler) http.Handler {
	return otelhttp.NewMiddleware("graph-admin-api",
		otelhttp.WithMeterProvider(deps.Meters),
		otelhttp.WithTracerProvider(deps.Tracers),
		otelhttp.WithPropagators(propagation.TraceContext{}),
		otelhttp.WithFilter(isNotProbe),
	)
}

func isNotProbe(r *http.Request) bool {
	_, quiet := quietPaths[r.URL.Path]
	return !quiet
}

func OpenAPISpec() ([]byte, error) {
	api := registerAPI(chi.NewRouter(), Deps{Log: slog.New(slog.DiscardHandler)})
	return api.OpenAPI().YAML()
}

func registerAPI(router chi.Router, deps Deps) huma.API {
	config := huma.DefaultConfig(apiTitle, apiVersion)
	config.CreateHooks = nil

	api := humachi.New(router, config)
	registerHealth(api)
	registerScenarios(api, &scenarioHandlers{scenario: deps.Scenarios, log: deps.Log})
	registerData(api, &dataHandlers{data: deps.Data, log: deps.Log})

	return api
}
