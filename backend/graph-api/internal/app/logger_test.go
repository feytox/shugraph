package app

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/metric/noop"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/feytox/shugraph/backend/graph-api/internal/handler"
)

func TestLoggerAddsTraceID(t *testing.T) {
	var output bytes.Buffer

	log := slog.New(requestContextHandler{slog.NewJSONHandler(&output, nil)})

	ctx, span := sdktrace.NewTracerProvider().Tracer("test").Start(t.Context(), "request")
	defer span.End()

	log.InfoContext(ctx, "http request")

	var record map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &record))
	require.Equal(t, span.SpanContext().TraceID().String(), record["trace_id"])
}

func TestLoggerOmitsTraceIDOutsideRequest(t *testing.T) {
	var output bytes.Buffer

	log := slog.New(requestContextHandler{slog.NewJSONHandler(&output, nil)})
	log.InfoContext(t.Context(), "startup")

	var record map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &record))
	require.NotContains(t, record, "trace_id")
}

func TestAccessLogKeepsCallerTraceID(t *testing.T) {
	const callerTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"

	var output bytes.Buffer

	router, err := handler.New(handler.Deps{
		Log:     slog.New(requestContextHandler{slog.NewJSONHandler(&output, nil)}),
		Meters:  noop.NewMeterProvider(),
		Tracers: sdktrace.NewTracerProvider(),
	})
	require.NoError(t, err)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/groups/not-a-uuid", nil)
	request.Header.Set("traceparent", "00-"+callerTraceID+"-00f067aa0ba902b7-01")
	router.ServeHTTP(httptest.NewRecorder(), request)

	var record map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &record))
	require.Equal(t, "http request", record["msg"])
	require.Equal(t, callerTraceID, record["trace_id"])
}
