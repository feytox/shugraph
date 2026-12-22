//go:build integration

package app

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type metricPoint struct {
	name       string
	attributes attribute.Distinct
}

func TestMetrics_GrowAfterEventsAndDecision(t *testing.T) {
	clearEventTables(t)

	before := collectMetricPoints(t)

	sc := loadScenario(t, "device_farm")
	playScenario(t, sc)

	eventsByType := map[string]float64{}
	for _, raw := range sc.Events {
		eventsByType[decodeScenarioEvent(t, raw).Type]++
	}

	firstLogin := newLogin()
	require.Equal(t, http.StatusCreated, putEvent(t, loginsPath+"metrics-login", firstLogin))
	require.Equal(t, http.StatusNoContent, putEvent(t, loginsPath+"metrics-login", firstLogin))

	changedLogin := newLogin()
	changedLogin.DeviceID = "device-changed"
	require.Equal(t, http.StatusConflict, putEvent(t, loginsPath+"metrics-login", changedLogin))

	var farmID string
	require.NoError(t, testPool.QueryRow(t.Context(), "SELECT id::text FROM groups WHERE scheme = 'farm'").Scan(&farmID))
	approveFarm(t, farmID)

	grown := pointsGrowth(before, collectMetricPoints(t))

	require.Equal(t, eventsByType["login"]+1, grown[eventsPoint("login", "201")])
	require.Equal(t, eventsByType["transfer"], grown[eventsPoint("transfer", "201")])
	require.Equal(t, 1.0, grown[eventsPoint("login", "204")])
	require.Equal(t, 1.0, grown[eventsPoint("login", "409")])
	require.Equal(t, 1.0, grown[schemePoint("shugraph.groups.found", "farm")])
	require.Equal(t, 1.0, grown[metricPoint{
		name:       "shugraph.group.decisions",
		attributes: attributes(attribute.String("scheme", "farm"), attribute.String("decision", "approved")),
	}])

	for _, scheme := range []string{"farm", "address", "ring", "chain"} {
		require.Equal(t, eventsByType["login"]+1, grown[assemblyPoint(scheme, "login")], scheme)
		require.Equal(t, eventsByType["transfer"], grown[assemblyPoint(scheme, "transfer")], scheme)
	}
}

func eventsPoint(eventType, result string) metricPoint {
	return metricPoint{
		name:       "shugraph.events.accepted",
		attributes: attributes(attribute.String("event_type", eventType), attribute.String("result", result)),
	}
}

func schemePoint(name, scheme string) metricPoint {
	return metricPoint{name: name, attributes: attributes(attribute.String("scheme", scheme))}
}

func assemblyPoint(scheme, eventType string) metricPoint {
	return metricPoint{
		name:       "shugraph.group.assembly.duration",
		attributes: attributes(attribute.String("scheme", scheme), attribute.String("event_type", eventType)),
	}
}

func attributes(values ...attribute.KeyValue) attribute.Distinct {
	set := attribute.NewSet(values...)
	return set.Equivalent()
}

func collectMetricPoints(t *testing.T) map[metricPoint]float64 {
	t.Helper()

	var collected metricdata.ResourceMetrics
	require.NoError(t, testMetrics.Collect(t.Context(), &collected))

	points := map[metricPoint]float64{}

	for _, scope := range collected.ScopeMetrics {
		for _, m := range scope.Metrics {
			switch data := m.Data.(type) {
			case metricdata.Sum[int64]:
				for _, point := range data.DataPoints {
					points[metricPoint{name: m.Name, attributes: point.Attributes.Equivalent()}] = float64(point.Value)
				}
			case metricdata.Histogram[float64]:
				for _, point := range data.DataPoints {
					points[metricPoint{name: m.Name, attributes: point.Attributes.Equivalent()}] = float64(point.Count)
				}
			}
		}
	}

	return points
}

func pointsGrowth(before, after map[metricPoint]float64) map[metricPoint]float64 {
	growth := make(map[metricPoint]float64, len(after))
	for point, value := range after {
		growth[point] = value - before[point]
	}

	return growth
}
