package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/propagation"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/config"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/graphapi"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/handler"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/logattr"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/repository"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/service"
	scenariosfs "github.com/feytox/shugraph/backend/graph-admin-api/scenarios"
)

func Serve(ctx context.Context, log *slog.Logger, version string) error {
	cfg, err := config.Load[config.Serve]()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	srv, err := newServer(ctx, cfg, log, version)
	if err != nil {
		return err
	}

	return srv.run(ctx)
}

type stopper interface {
	Stop()
}

type server struct {
	log             *slog.Logger
	httpServer      *http.Server
	shutdownTimeout time.Duration
	scenarioStopper stopper
	telemetry       telemetry
}

func newServer(ctx context.Context, cfg config.Serve, log *slog.Logger, version string) (*server, error) {
	telemetry, err := newTelemetry(ctx, cfg.Telemetry, log, version)
	if err != nil {
		return nil, err
	}

	graph, err := newGraphAPIClient(cfg.GraphAPI, telemetry)
	if err != nil {
		return nil, errors.Join(err, telemetry.shutdown(ctx))
	}

	operationLock := &sync.Mutex{}

	scenarios, err := service.NewScenarioService(graph, repository.NewScenarioReadOnlyRepository(scenariosfs.FS), operationLock, log, telemetry.meters)
	if err != nil {
		return nil, errors.Join(err, telemetry.shutdown(ctx))
	}

	data := service.NewDataService(graph, operationLock)

	httpServer := &http.Server{
		Addr:              net.JoinHostPort("", strconv.Itoa(cfg.HTTP.Port)),
		Handler:           newRouter(scenarios, data, log, telemetry),
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	return &server{
		log:             log,
		httpServer:      httpServer,
		shutdownTimeout: cfg.HTTP.ShutdownTimeout,
		scenarioStopper: scenarios,
		telemetry:       telemetry,
	}, nil
}

func newGraphAPIClient(cfg config.GraphAPI, telemetry telemetry) (*graphapi.Client, error) {
	return graphapi.New(cfg.URL, &http.Client{
		Timeout: cfg.Timeout,
		Transport: otelhttp.NewTransport(http.DefaultTransport,
			otelhttp.WithMeterProvider(telemetry.meters),
			otelhttp.WithTracerProvider(telemetry.tracers),
			otelhttp.WithPropagators(propagation.TraceContext{}),
		),
	})
}

func newRouter(scenarios *service.ScenarioService, data *service.DataService, log *slog.Logger, telemetry telemetry) http.Handler {
	return handler.New(handler.Deps{
		Scenarios: scenarios,
		Data:      data,
		Log:       log,
		Meters:    telemetry.meters,
		Tracers:   telemetry.tracers,
	})
}

func (s *server) run(ctx context.Context) error {
	serveErr := make(chan error, 1)

	go func() {
		s.log.Info("http server listening", "addr", s.httpServer.Addr)

		serveErr <- s.httpServer.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
	case <-ctx.Done():
		s.log.Info("shutdown signal received")
	}

	s.shutdown()

	return nil
}

func (s *server) shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.log.Error("http server shutdown failed", logattr.Error(err))
	}

	s.log.Info("stopping scenarios")
	s.scenarioStopper.Stop()

	if err := s.telemetry.shutdown(ctx); err != nil {
		s.log.Error("telemetry shutdown failed", logattr.Error(err))
	}

	s.log.Info("shutdown complete")
}
