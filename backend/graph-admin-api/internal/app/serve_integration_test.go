//go:build integration

package app

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/domain"
	"github.com/feytox/shugraph/backend/graph-admin-api/internal/graphapi/oapi"
	scenariosfs "github.com/feytox/shugraph/backend/graph-admin-api/scenarios"
	"github.com/stretchr/testify/require"

	"github.com/feytox/shugraph/backend/graph-admin-api/internal/config"
)

type receivedRequest struct {
	method  string
	path    string
	body    []byte
	readErr error
}

func TestRunScenarioIntegration(t *testing.T) {
	scenarioName := "ring"
	expected := loadExpectedEvents(t, scenarioName)

	graphAPIStatus := &atomic.Int32{}
	graphAPI, received := startFakeGraphAPI(t, graphAPIStatus, len(expected))

	srv := startServer(t, graphAPI.URL)
	t.Cleanup(srv.scenarioStopper.Stop)

	t.Run("scenarios is run", func(t *testing.T) {
		graphAPIStatus.Store(http.StatusCreated)

		rec := request(t, srv, http.MethodPost, "/admin-api/v1/scenarios/"+scenarioName+"/run?delay_s=0")
		require.Equal(t, http.StatusAccepted, rec.Code)

		for _, want := range expected {
			select {
			case got := <-received:
				require.NoError(t, validateRequest(got, want))
			case <-time.After(10 * time.Second):
				require.Fail(t, "timed out waiting for scenario events")
			}
		}

		require.Empty(t, received)
	})

	t.Run("non exist scenario send not found", func(t *testing.T) {
		rec := request(t, srv, http.MethodPost, "/admin-api/v1/scenarios/nonexistent_scenario/run")
		require.Equal(t, http.StatusNotFound, rec.Code)
		require.Empty(t, received)
	})
}

func TestScenarioConflictIntegration(t *testing.T) {
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})

	var (
		startOnce   sync.Once
		eventStatus atomic.Int32
		done        = make(chan struct{}, 1)
	)

	eventStatus.Store(http.StatusCreated)

	expected := loadExpectedEvents(t, "device_farm")

	var sentCount atomic.Int32

	graphAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch req.URL.Path {
		case "/api/v1/admin/data/cleanup", "/api/v1/admin/data/reset":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"deleted_groups":1,"deleted_events":2}`))
		default:
			startOnce.Do(func() {
				close(firstStarted)

				select {
				case <-releaseFirst:
				case <-req.Context().Done():
				}
			})

			status := int(eventStatus.Load())
			w.WriteHeader(status)

			if status >= http.StatusBadRequest || int(sentCount.Add(1)) == len(expected) {
				select {
				case done <- struct{}{}:
				default:
				}
			}
		}
	}))
	t.Cleanup(graphAPI.Close)

	srv := startServer(t, graphAPI.URL)
	t.Cleanup(srv.scenarioStopper.Stop)

	rec := requestWithBody(t, srv, http.MethodPost, "/admin-api/v1/scenarios/device_farm/run?delay_s=0", "")
	require.Equal(t, http.StatusAccepted, rec.Code)

	<-firstStarted

	for _, tc := range []struct {
		name string
		path string
		body string
	}{
		{name: "another scenario", path: "/admin-api/v1/scenarios/shared_address/run?delay_s=0"},
		{name: "same scenario", path: "/admin-api/v1/scenarios/device_farm/run?delay_s=0"},
		{name: "cleanup", path: "/admin-api/v1/data/cleanup", body: `{}`},
		{name: "reset", path: "/admin-api/v1/data/reset"},
	} {
		t.Run("rejects "+tc.name+" while running", func(t *testing.T) {
			conflictRec := requestWithBody(t, srv, http.MethodPost, tc.path, tc.body)
			require.Equal(t, http.StatusConflict, conflictRec.Code)
			require.Contains(t, conflictRec.Body.String(), `"detail":"Дождитесь окончания текущего сценария или очистки"`)
		})
	}

	close(releaseFirst)

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		require.Fail(t, "timed out waiting for scenario completion")
	}

	// Wait until the scenario goroutine releases the lock after finishing the final HTTP call.
	require.Eventually(t, func() bool {
		return requestWithBody(t, srv, http.MethodPost, "/admin-api/v1/data/cleanup", `{}`).Code == http.StatusOK
	}, 5*time.Second, 10*time.Millisecond)

	resetRec := requestWithBody(t, srv, http.MethodPost, "/admin-api/v1/data/reset", "")
	require.Equal(t, http.StatusOK, resetRec.Code)

	// Verify lock is also released when a scenario fails mid-run.
	eventStatus.Store(http.StatusInternalServerError)

	rec = requestWithBody(t, srv, http.MethodPost, "/admin-api/v1/scenarios/ring/run?delay_s=0", "")
	require.Equal(t, http.StatusAccepted, rec.Code)

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		require.Fail(t, "timed out waiting for failed scenario")
	}

	require.Eventually(t, func() bool {
		return requestWithBody(t, srv, http.MethodPost, "/admin-api/v1/data/reset", "").Code == http.StatusOK
	}, 5*time.Second, 10*time.Millisecond)

	eventStatus.Store(http.StatusCreated)

	rec = requestWithBody(t, srv, http.MethodPost, "/admin-api/v1/scenarios/shared_address/run?delay_s=0", "")
	require.Equal(t, http.StatusAccepted, rec.Code)
}

func startFakeGraphAPI(t *testing.T, status *atomic.Int32, expectedCount int) (*httptest.Server, <-chan receivedRequest) {
	t.Helper()

	received := make(chan receivedRequest, expectedCount)

	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, readErr := io.ReadAll(req.Body)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(int(status.Load()))

		select {
		case received <- receivedRequest{
			method:  req.Method,
			path:    req.URL.Path,
			body:    body,
			readErr: readErr,
		}:
		default:
		}
	}))
	t.Cleanup(graph.Close)

	return graph, received
}

func validateRequest(got receivedRequest, expected expectedEvent) error {
	if got.readErr != nil {
		return fmt.Errorf("event %q: read body: %w", expected.EventID, got.readErr)
	}

	if got.method != http.MethodPut {
		return fmt.Errorf("event %q: expected %s method, got %s", expected.EventID, http.MethodPut, got.method)
	}

	if got.path != expected.Path {
		return fmt.Errorf("event %q: expected path %s, got %s", expected.EventID, expected.Path, got.path)
	}

	switch expected.Type {
	case domain.EventTypeLogin:
		return matchPayload(got.body, expected.EventID, *expected.Login, func(p oapi.LoginPayload) oapi.LoginPayload {
			p.OccurredAt = p.OccurredAt.UTC()
			return p
		})
	case domain.EventTypeTransfer:
		return matchPayload(got.body, expected.EventID, *expected.Transfer, func(p oapi.TransferPayload) oapi.TransferPayload {
			p.OccurredAt = p.OccurredAt.UTC()
			return p
		})
	default:
		return fmt.Errorf("event %q: unknown expected type %q", expected.EventID, expected.Type)
	}
}

func matchPayload[T comparable](body []byte, eventID string, want T, normalize func(T) T) error {
	var actual T

	err := json.Unmarshal(body, &actual)
	if err != nil {
		return fmt.Errorf("event %q: unmarshal payload: %w", eventID, err)
	}

	actual = normalize(actual)
	want = normalize(want)

	if actual != want {
		return fmt.Errorf("event %q: wrong payload:\ngot:  %+v\nwant: %+v", eventID, actual, want)
	}

	return nil
}

func startServer(t *testing.T, graphAPIURL string) *server {
	t.Helper()

	cfg, err := env.ParseAsWithOptions[config.Serve](env.Options{Environment: map[string]string{
		"GRAPH_API_URL": graphAPIURL,
	}})
	require.NoError(t, err)

	log := slog.New(slog.DiscardHandler)

	srv, err := newServer(t.Context(), cfg, log, "test")
	require.NoError(t, err)

	return srv
}

func request(t *testing.T, srv *server, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	return requestWithBody(t, srv, method, path, "")
}

func requestWithBody(t *testing.T, srv *server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	return rec
}

type expectedEvent struct {
	EventID  string
	Path     string
	Type     string
	Login    *oapi.LoginPayload
	Transfer *oapi.TransferPayload
}

func loadExpectedEvents(t *testing.T, scenarioName string) []expectedEvent {
	t.Helper()

	raw, err := fs.ReadFile(scenariosfs.FS, scenarioName+".json")
	require.NoError(t, err)

	var scenario struct {
		Events []json.RawMessage `json:"events"`
	}

	err = json.Unmarshal(raw, &scenario)
	require.NoError(t, err)

	expected := make([]expectedEvent, 0, len(scenario.Events))

	for _, rawEvent := range scenario.Events {
		var meta struct {
			EventID string `json:"event_id"`
			Type    string `json:"type"`
		}

		err = json.Unmarshal(rawEvent, &meta)
		require.NoError(t, err)

		switch meta.Type {
		case domain.EventTypeLogin:
			var payload oapi.LoginPayload

			err = json.Unmarshal(rawEvent, &payload)
			require.NoError(t, err)

			expected = append(expected, expectedEvent{
				EventID: meta.EventID,
				Path:    fmt.Sprintf("/api/v1/events/logins/%s", meta.EventID),
				Type:    meta.Type,
				Login:   &payload,
			})
		case domain.EventTypeTransfer:
			var payload oapi.TransferPayload

			err = json.Unmarshal(rawEvent, &payload)
			require.NoError(t, err)

			expected = append(expected, expectedEvent{
				EventID:  meta.EventID,
				Path:     fmt.Sprintf("/api/v1/events/transfers/%s", meta.EventID),
				Type:     meta.Type,
				Transfer: &payload,
			})
		default:
			require.Failf(t, "unexpected event type", "event_id=%s type=%s", meta.EventID, meta.Type)
		}
	}

	return expected
}
