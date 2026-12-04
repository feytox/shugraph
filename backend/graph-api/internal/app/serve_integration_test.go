//go:build integration

package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/feytox/shugraph/backend/graph-api/internal/config"
	"github.com/feytox/shugraph/backend/graph-api/internal/handler"
	pgdb "github.com/feytox/shugraph/backend/graph-api/internal/postgres"
	"github.com/feytox/shugraph/backend/graph-api/internal/repository"
	"github.com/feytox/shugraph/backend/graph-api/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	serverURL string
	testPool  *pgxpool.Pool
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("users"),
		postgres.WithUsername("users"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		slog.Error("Could not start postgres", "err", err)
		return 1
	}

	defer func(pgContainer *postgres.PostgresContainer, ctx context.Context) {
		err := pgContainer.Terminate(ctx)
		if err != nil {
			slog.Error("Could not terminate postgres container", "err", err)
		}
	}(pgContainer, ctx)

	dbURL, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		slog.Error("Could not get connection string to postgres", "err", err)
		return 1
	}

	dbCfg, err := env.ParseAsWithOptions[config.Database](env.Options{Environment: map[string]string{
		"DATABASE_URL": dbURL,
	}})
	if err != nil {
		slog.Error("could not parse database config", "err", err)
		return 1
	}

	testPool, err = pgdb.Connect(ctx, dbCfg)
	if err != nil {
		slog.Error("Could not connect to postgres", "err", err)
		return 1
	}
	defer testPool.Close()

	groupsCfg, err := config.Load[config.Groups]()
	if err != nil {
		slog.Error("could not parse groups config", "err", err)
		return 1
	}

	repo := repository.NewPgNoteRepository(testPool)
	noteService := service.NewNoteService(repo)
	eventService := service.NewEventService(inTx(testPool, pgx.TxOptions{}, eventRepositories), groupsCfg.Rules())
	groupService := service.NewGroupService(repository.NewPgGroupRepository(testPool), inTx(testPool, snapshotTx, groupRepositories),
		inTx(testPool, pgx.TxOptions{}, solutionRepositories))

	errMigrate := pgdb.Migrate(ctx, testPool, slog.Default())
	if errMigrate != nil {
		slog.Error("could not migrate", "err", errMigrate)
		return 1
	}

	server := httptest.NewServer(handler.New(handler.Deps{
		Notes:    noteService,
		Events:   eventService,
		Groups:   groupService,
		Database: testPool,
		Log:      slog.Default(),
	}))
	defer server.Close()

	serverURL = server.URL

	return m.Run()
}

func TestEndpoints_Health(t *testing.T) {
	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{name: "Success_Health", path: "/healthz", expectedStatus: http.StatusOK},
		{name: "Success_Ready", path: "/readyz", expectedStatus: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, serverURL+tc.path, nil)
			require.NoError(t, err)

			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			require.Equal(t, tc.expectedStatus, resp.StatusCode)

			errBody := resp.Body.Close()
			if errBody != nil {
				slog.Error("Can not close response body", "err", errBody)
			}
		})
	}
}

type whoamiResponse struct {
	Login  string   `json:"login"`
	Name   string   `json:"name"`
	Groups []string `json:"groups"`
}

func TestEndpoint_User(t *testing.T) {
	tests := []struct {
		name           string
		headers        map[string]string
		expectedStatus int
		expectedBody   *whoamiResponse
	}{
		{
			name: "Success_ValidHeders",
			headers: map[string]string{
				"Remote-User":   remoteUser,
				"Remote-Name":   remoteName,
				"Remote-Groups": "admins,analysts",
			},
			expectedStatus: http.StatusOK,
			expectedBody: &whoamiResponse{
				Login:  remoteUser,
				Name:   remoteName,
				Groups: []string{"admins", "analysts"},
			},
		},
		{
			name:           "Success_OnlyUserHeader",
			headers:        map[string]string{"Remote-User": remoteUser},
			expectedStatus: http.StatusOK,
			expectedBody: &whoamiResponse{
				Login:  remoteUser,
				Groups: []string{},
			},
		},
		{
			name:           "Success_WithoutHeaders",
			headers:        map[string]string{},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(
				t.Context(),
				http.MethodGet,
				serverURL+"/api/v1/whoami",
				nil,
			)
			require.NoError(t, err)

			req.Header.Set("Content-Type", "application/json")

			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}

			getUser, err := http.DefaultClient.Do(req)
			require.NoError(t, err)

			defer func() { _ = getUser.Body.Close() }()

			require.Equal(t, tc.expectedStatus, getUser.StatusCode)

			if tc.expectedStatus == http.StatusOK {
				var got whoamiResponse

				require.NoError(t, json.NewDecoder(getUser.Body).Decode(&got))
				require.Equal(t, tc.expectedBody, &got)
			}
		})
	}

	t.Run("Success_GetAll", func(t *testing.T) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, serverURL+"/api/v1/notes", nil)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, resp.StatusCode)

		errBody := resp.Body.Close()
		if errBody != nil {
			slog.Error("Can not close response body", "err", errBody)
		}
	})
}

func TestEndpoint_Notes(t *testing.T) {
	tests := []struct {
		name           string
		request        string
		expectedStatus int
	}{
		{name: "Success_ValidBody", request: `{"text": "test"}`, expectedStatus: http.StatusCreated},
		{name: "BadRequest_InvalidBody", request: `{text: "test"}`, expectedStatus: http.StatusBadRequest},
		{name: "UnprocessableEntity_EmptyBody", request: `{}`, expectedStatus: http.StatusUnprocessableEntity},
		{name: "UnprocessableEntity_EmptyNote", request: `{"text": ""}`, expectedStatus: http.StatusUnprocessableEntity},
		{name: "UnprocessableEntity_WithoutNote", request: `{"note": "test"}`, expectedStatus: http.StatusUnprocessableEntity},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				serverURL+"/api/v1/notes",
				strings.NewReader(tc.request),
			)
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			postNote, err := http.DefaultClient.Do(req)
			require.NoError(t, err)

			require.Equal(t, tc.expectedStatus, postNote.StatusCode)

			errBody := postNote.Body.Close()
			if errBody != nil {
				slog.Error("Can not close response body", "err", errBody)
			}
		})
	}

	t.Run("Success_GetAll", func(t *testing.T) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, serverURL+"/api/v1/notes", nil)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, resp.StatusCode)

		errBody := resp.Body.Close()
		if errBody != nil {
			slog.Error("Can not close response body", "err", errBody)
		}
	})
}
