package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const (
	apiTitle   = "Graph API"
	apiVersion = "1.0.0"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type Deps struct {
	Events   EventService
	Groups   GroupService
	Data     DataService
	Database Pinger
	Log      *slog.Logger
	Meters   metric.MeterProvider
	Tracers  trace.TracerProvider
}

func New(deps Deps) (http.Handler, error) {
	router := chi.NewRouter()
	router.Use(middleware.RequestID, instrument(deps), accessLog(deps.Log), recoverPanics(deps.Log))

	if _, err := registerAPI(router, deps); err != nil {
		return nil, err
	}

	return router, nil
}

func instrument(deps Deps) func(http.Handler) http.Handler {
	return otelhttp.NewMiddleware("graph-api",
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
	api, err := registerAPI(chi.NewRouter(), Deps{Log: slog.New(slog.DiscardHandler), Meters: noop.NewMeterProvider()})
	if err != nil {
		return nil, err
	}

	return api.OpenAPI().YAML()
}

func registerAPI(router chi.Router, deps Deps) (huma.API, error) {
	config := huma.DefaultConfig(apiTitle, apiVersion)
	config.CreateHooks = nil

	api := humachi.New(router, config)
	registerHealth(api, &healthHandlers{database: deps.Database, log: deps.Log})

	accepted, err := newEventMetrics(deps.Meters)
	if err != nil {
		return nil, err
	}

	registerEvents(api, &eventHandlers{events: deps.Events, log: deps.Log, metrics: accepted})
	registerGroups(api, &groupHandlers{groups: deps.Groups, log: deps.Log})
	registerAdminData(api, &dataHandlers{data: deps.Data, log: deps.Log})

	registerUser(api)

	return api, nil
}
