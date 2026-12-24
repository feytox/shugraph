package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestDomainCountersStartAtZeroForEveryScheme(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	meters := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))

	_, err := newAssemblyMetrics(meters)
	require.NoError(t, err)
	_, err = newDecisionMetrics(meters)
	require.NoError(t, err)

	points := counterPoints(t, reader)

	assert.Equal(t, []int64{0, 0, 0, 0}, points["shugraph.groups.found"])
	assert.Equal(t, []int64{0, 0, 0, 0, 0, 0, 0, 0}, points["shugraph.group.decisions"])
}

func counterPoints(t *testing.T, reader *sdkmetric.ManualReader) map[string][]int64 {
	t.Helper()

	var collected metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &collected))

	points := make(map[string][]int64)

	for _, scope := range collected.ScopeMetrics {
		for _, counter := range scope.Metrics {
			sum, isCounter := counter.Data.(metricdata.Sum[int64])
			if !isCounter {
				continue
			}

			for _, point := range sum.DataPoints {
				points[counter.Name] = append(points[counter.Name], point.Value)
			}
		}
	}

	return points
}
