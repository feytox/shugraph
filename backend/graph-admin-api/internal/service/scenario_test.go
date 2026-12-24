package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/graphapi/oapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/metric/noop"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/trace"
)

const validScenarioJSON = `{
  "name": "test_scenario",
  "events": [
    {
      "event_id": "evt-login-1",
      "type": "login",
      "occurred_at": "2026-11-12T13:20:00Z",
      "account_id": "acc-1",
      "client_id": "cli-1",
      "device_id": "dev-1",
      "address_id": "192.168.1.1"
    },
    {
      "event_id": "evt-transfer-1",
      "type": "transfer",
      "occurred_at": "2026-11-12T13:30:00Z",
      "from_account_id": "acc-1",
      "from_client_id": "cli-1",
      "to_account_id": "acc-2",
      "to_client_id": "cli-2",
      "amount": 50000
    }
  ]
}`

const invalidScenarioJSON = `{
  "name": "test_invalid_scenario",
  "events": [
{
      "event_id": "evt-login-1",
      "type": "login",
      "occurred_at": "2026-11-12T13:20:00Z",
      "account_id": "acc-1",
      "client_id": "cli-1",
      "device_id": "dev-1",
      "address_id": "192.168.1.1"
    },
    {
      "event_id": "evt-exit-1",
      "type": "exit",
      "occurred_at": "2026-11-12T13:20:00Z",
      "account_id": "acc-1",
      "client_id": "cli-1",
      "device_id": "dev-1",
      "address_id": "192.168.1.1"
    }
  ]
}`

type eventAPIMock struct {
	login    func(ctx context.Context, eventID string, payload oapi.LoginPayload) error
	transfer func(ctx context.Context, eventID string, payload oapi.TransferPayload) error
}

func (m eventAPIMock) LoginEvent(ctx context.Context, eventID string, payload oapi.LoginPayload) error {
	if m.login != nil {
		return m.login(ctx, eventID, payload)
	}

	return nil
}

func (m eventAPIMock) TransferEvent(ctx context.Context, eventID string, payload oapi.TransferPayload) error {
	if m.transfer != nil {
		return m.transfer(ctx, eventID, payload)
	}

	return nil
}

type scenarioRepositoryMock struct {
	getScenarios func(name string) (*domain.Scenario, error)
	names        []string
}

func (r scenarioRepositoryMock) ListNames() ([]string, error) {
	return r.names, nil
}

func (r scenarioRepositoryMock) GetByName(name string) (*domain.Scenario, error) {
	if r.getScenarios != nil {
		return r.getScenarios(name)
	}

	return nil, nil
}

func TestScenarioServiceRunSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		domainScenario := testScenario(t, validScenarioJSON)

		var sent []string

		api := &eventAPIMock{
			login: func(ctx context.Context, eventID string, payload oapi.LoginPayload) error {
				sent = append(sent, eventID)

				assert.Equal(t, oapi.LoginPayload{
					AccountId:  "acc-1",
					ClientId:   "cli-1",
					DeviceId:   "dev-1",
					AddressId:  "192.168.1.1",
					OccurredAt: time.Date(2026, time.November, 12, 13, 20, 0, 0, time.UTC),
				}, payload)

				return nil
			},
			transfer: func(ctx context.Context, eventID string, payload oapi.TransferPayload) error {
				sent = append(sent, eventID)

				assert.Equal(t, oapi.TransferPayload{
					Amount:        50000,
					FromAccountId: "acc-1",
					FromClientId:  "cli-1",
					ToAccountId:   "acc-2",
					ToClientId:    "cli-2",
					OccurredAt:    time.Date(2026, time.November, 12, 13, 30, 0, 0, time.UTC),
				}, payload)

				return nil
			},
		}

		repo := scenarioRepositoryMock{
			getScenarios: func(name string) (*domain.Scenario, error) {
				assert.Equal(t, domainScenario.Name, name)

				return domainScenario, nil
			},
		}

		logger := slog.New(slog.DiscardHandler)
		svc := newTestScenarioService(t, api, repo, logger)
		t.Cleanup(svc.Stop)

		err := svc.Run(t.Context(), domainScenario.Name, 0)
		require.NoError(t, err)

		synctest.Wait()
		assert.Equal(t, []string{"evt-login-1", "evt-transfer-1"}, sent)
	})
}

func TestScenarioServiceRunInvalidType(t *testing.T) {
	domainScenario := testScenario(t, invalidScenarioJSON)
	api := &eventAPIMock{
		login: func(ctx context.Context, eventID string, payload oapi.LoginPayload) error {
			t.Error("event must not be sent")
			return nil
		},
		transfer: func(ctx context.Context, eventID string, payload oapi.TransferPayload) error {
			t.Error("event must not be sent")
			return nil
		},
	}
	repo := scenarioRepositoryMock{
		getScenarios: func(name string) (*domain.Scenario, error) {
			return domainScenario, nil
		},
	}
	logger := slog.New(slog.DiscardHandler)
	svc := newTestScenarioService(t, api, repo, logger)
	t.Cleanup(svc.Stop)

	err := svc.Run(t.Context(), domainScenario.Name, 0)
	require.Error(t, err)
}

func TestScenarioServiceRunStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		domainScenario := testScenario(t, validScenarioJSON)
		transferCalled := false
		firstEventStarted := make(chan struct{})
		api := &eventAPIMock{
			login: func(ctx context.Context, eventID string, payload oapi.LoginPayload) error {
				close(firstEventStarted)
				return nil
			},
			transfer: func(ctx context.Context, eventID string, payload oapi.TransferPayload) error {
				transferCalled = true
				return nil
			},
		}
		repo := scenarioRepositoryMock{
			getScenarios: func(name string) (*domain.Scenario, error) {
				return domainScenario, nil
			},
		}

		logger := slog.New(slog.DiscardHandler)
		svc := newTestScenarioService(t, api, repo, logger)
		t.Cleanup(svc.Stop)

		err := svc.Run(t.Context(), domainScenario.Name, 1*time.Second)
		require.NoError(t, err)

		<-firstEventStarted
		svc.Stop()

		assert.False(t, transferCalled)
	})
}

func testScenario(t *testing.T, scenarioJSON string) *domain.Scenario {
	t.Helper()

	var s domain.Scenario

	err := json.Unmarshal([]byte(scenarioJSON), &s)
	require.NoError(t, err)

	return &s
}

func TestScenarioServiceRunCountsStartedRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		domainScenario := testScenario(t, validScenarioJSON)
		repo := scenarioRepositoryMock{
			getScenarios: func(name string) (*domain.Scenario, error) {
				return domainScenario, nil
			},
			names: []string{domainScenario.Name, "idle_scenario"},
		}
		reader := sdkmetric.NewManualReader()

		svc, err := NewScenarioService(&eventAPIMock{}, repo, &sync.Mutex{}, slog.New(slog.DiscardHandler),
			sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
		require.NoError(t, err)
		t.Cleanup(svc.Stop)

		require.NoError(t, svc.Run(t.Context(), domainScenario.Name, 0))
		synctest.Wait()
		require.NoError(t, svc.Run(t.Context(), domainScenario.Name, 0))
		synctest.Wait()

		assert.Equal(t, map[string]int64{domainScenario.Name: 2, "idle_scenario": 0}, scenarioRuns(t, reader))
	})
}

func TestScenarioServiceRunDoesNotCountRejectedRun(t *testing.T) {
	domainScenario := testScenario(t, invalidScenarioJSON)
	repo := scenarioRepositoryMock{
		getScenarios: func(name string) (*domain.Scenario, error) {
			return domainScenario, nil
		},
		names: []string{domainScenario.Name},
	}
	reader := sdkmetric.NewManualReader()

	svc, err := NewScenarioService(&eventAPIMock{}, repo, &sync.Mutex{}, slog.New(slog.DiscardHandler),
		sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	require.NoError(t, err)
	t.Cleanup(svc.Stop)

	require.Error(t, svc.Run(t.Context(), domainScenario.Name, 0))

	assert.Equal(t, map[string]int64{domainScenario.Name: 0}, scenarioRuns(t, reader))
}

func TestScenarioServiceRunKeepsRequestTrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		domainScenario := testScenario(t, validScenarioJSON)
		repo := scenarioRepositoryMock{
			getScenarios: func(name string) (*domain.Scenario, error) {
				return domainScenario, nil
			},
		}

		requestTrace := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{1}})
		requestCtx, finishRequest := context.WithCancel(trace.ContextWithSpanContext(t.Context(), requestTrace))

		var sentTraces []trace.TraceID

		api := &eventAPIMock{
			login: func(ctx context.Context, _ string, _ oapi.LoginPayload) error {
				sentTraces = append(sentTraces, trace.SpanContextFromContext(ctx).TraceID())
				return ctx.Err()
			},
			transfer: func(ctx context.Context, _ string, _ oapi.TransferPayload) error {
				sentTraces = append(sentTraces, trace.SpanContextFromContext(ctx).TraceID())
				return errors.New("graph-api is down")
			},
		}

		failures := &failureLog{}
		svc := newTestScenarioService(t, api, repo, slog.New(failures))
		t.Cleanup(svc.Stop)

		require.NoError(t, svc.Run(requestCtx, domainScenario.Name, time.Second))
		finishRequest()
		time.Sleep(3 * time.Second)
		synctest.Wait()

		assert.Equal(t, []trace.TraceID{requestTrace.TraceID(), requestTrace.TraceID()}, sentTraces)
		assert.Equal(t, []scenarioFailure{{traceID: requestTrace.TraceID(), scenario: domainScenario.Name}}, failures.records)
	})
}

type scenarioFailure struct {
	traceID  trace.TraceID
	scenario string
}

type failureLog struct {
	slog.Handler
	records []scenarioFailure
}

func (l *failureLog) Enabled(context.Context, slog.Level) bool {
	return true
}

func (l *failureLog) Handle(ctx context.Context, record slog.Record) error {
	failure := scenarioFailure{traceID: trace.SpanContextFromContext(ctx).TraceID()}

	record.Attrs(func(attr slog.Attr) bool {
		if attr.Key == "scenario" {
			failure.scenario = attr.Value.String()
		}

		return true
	})

	l.records = append(l.records, failure)

	return nil
}

func scenarioRuns(t *testing.T, reader *sdkmetric.ManualReader) map[string]int64 {
	t.Helper()

	var collected metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &collected))
	require.Len(t, collected.ScopeMetrics, 1)

	runs := collected.ScopeMetrics[0].Metrics[0]
	require.Equal(t, "shugraph.scenario.runs", runs.Name)

	counts := make(map[string]int64)

	for _, point := range runs.Data.(metricdata.Sum[int64]).DataPoints {
		scenario, _ := point.Attributes.Value("scenario")
		counts[scenario.AsString()] = point.Value
	}

	return counts
}

func TestScenarioServiceRunRejectsConcurrentRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		domainScenario := testScenario(t, validScenarioJSON)
		repo := scenarioRepositoryMock{
			getScenarios: func(string) (*domain.Scenario, error) {
				return domainScenario, nil
			},
			names: []string{domainScenario.Name, "other_scenario"},
		}

		firstStarted := make(chan struct{})
		releaseFirst := make(chan struct{})

		api := &eventAPIMock{
			login: func(context.Context, string, oapi.LoginPayload) error {
				select {
				case <-firstStarted:
				default:
					close(firstStarted)
					<-releaseFirst
				}

				return nil
			},
		}

		reader := sdkmetric.NewManualReader()
		svc, err := NewScenarioService(api, repo, &sync.Mutex{}, slog.New(slog.DiscardHandler),
			sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
		require.NoError(t, err)
		t.Cleanup(svc.Stop)

		require.NoError(t, svc.Run(t.Context(), domainScenario.Name, 0))
		<-firstStarted

		assert.ErrorIs(t, svc.Run(t.Context(), domainScenario.Name, 0), domain.ErrOperationInProgress)
		assert.ErrorIs(t, svc.Run(t.Context(), "other_scenario", 0), domain.ErrOperationInProgress)
		assert.Equal(t, map[string]int64{domainScenario.Name: 1, "other_scenario": 0}, scenarioRuns(t, reader))

		close(releaseFirst)
		synctest.Wait()

		require.NoError(t, svc.Run(t.Context(), "other_scenario", 0))
		synctest.Wait()
		assert.Equal(t, map[string]int64{domainScenario.Name: 1, "other_scenario": 1}, scenarioRuns(t, reader))
	})
}

func TestScenarioServiceRunReleasesLockAfterError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		domainScenario := testScenario(t, validScenarioJSON)
		repo := scenarioRepositoryMock{
			getScenarios: func(string) (*domain.Scenario, error) {
				return domainScenario, nil
			},
		}

		shouldFail := true
		api := &eventAPIMock{
			login: func(context.Context, string, oapi.LoginPayload) error {
				if shouldFail {
					return errors.New("graph-api is down")
				}

				return nil
			},
		}

		svc := newTestScenarioService(t, api, repo, slog.New(slog.DiscardHandler))
		t.Cleanup(svc.Stop)

		require.NoError(t, svc.Run(t.Context(), domainScenario.Name, 0))
		synctest.Wait()

		shouldFail = false

		require.NoError(t, svc.Run(t.Context(), domainScenario.Name, 0))
		synctest.Wait()
	})
}

func newTestScenarioService(t *testing.T, api eventAPI, repo scenarioRepository, logger *slog.Logger) *ScenarioService {
	t.Helper()

	svc, err := NewScenarioService(api, repo, &sync.Mutex{}, logger, noop.NewMeterProvider())
	require.NoError(t, err)

	return svc
}
