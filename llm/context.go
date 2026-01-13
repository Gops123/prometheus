// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package llm

import (
	"context"
	"sort"
	"time"

	"github.com/prometheus/prometheus/storage"
)

// ContextBuilder builds PrometheusContext for LLM requests.
type ContextBuilder struct {
	config  Config
	querier storage.Querier
}

// NewContextBuilder creates a new context builder.
func NewContextBuilder(config Config, querier storage.Querier) *ContextBuilder {
	return &ContextBuilder{
		config:  config,
		querier: querier,
	}
}

// Build creates a PrometheusContext based on configuration.
func (cb *ContextBuilder) Build(ctx context.Context) (*PrometheusContext, error) {
	promCtx := &PrometheusContext{}

	// Get metric names if enabled
	if cb.config.Privacy.SendMetricNames && cb.config.ContextSettings.IncludeMetrics {
		metricNames, err := cb.getMetricNames(ctx)
		if err == nil {
			// Limit number of metrics based on privacy settings
			maxMetrics := cb.config.Privacy.MaxMetrics
			if len(metricNames) > maxMetrics {
				metricNames = metricNames[:maxMetrics]
			}
			promCtx.MetricNames = metricNames
		}
	}

	// Get label names if enabled
	if cb.config.Privacy.SendLabelNames && cb.config.ContextSettings.IncludeLabels {
		labelNames, err := cb.getLabelNames(ctx)
		if err == nil {
			// Limit number of labels based on privacy settings
			maxLabels := cb.config.Privacy.MaxLabels
			if len(labelNames) > maxLabels {
				labelNames = labelNames[:maxLabels]
			}
			promCtx.LabelNames = labelNames
		}
	}

	// Add sample queries
	promCtx.SampleQueries = cb.getSampleQueries()

	return promCtx, nil
}

// getMetricNames retrieves metric names from the TSDB.
func (cb *ContextBuilder) getMetricNames(ctx context.Context) ([]string, error) {
	if cb.querier == nil {
		return nil, nil
	}

	// Get label values for __name__ which contains all metric names
	labelValues, _, err := cb.querier.LabelValues(ctx, "__name__", nil)
	if err != nil {
		return nil, err
	}

	metrics := make([]string, 0, len(labelValues))
	for _, lv := range labelValues {
		metrics = append(metrics, lv)
	}

	// Sort for consistent ordering
	sort.Strings(metrics)

	return metrics, nil
}

// getLabelNames retrieves label names from the TSDB.
func (cb *ContextBuilder) getLabelNames(ctx context.Context) ([]string, error) {
	if cb.querier == nil {
		return nil, nil
	}

	labelNames, _, err := cb.querier.LabelNames(ctx, nil)
	if err != nil {
		return nil, err
	}

	// Filter out internal labels and sort
	filtered := make([]string, 0, len(labelNames))
	for _, name := range labelNames {
		if name != "__name__" {
			filtered = append(filtered, name)
		}
	}

	sort.Strings(filtered)

	return filtered, nil
}

// getSampleQueries returns common PromQL query examples.
func (cb *ContextBuilder) getSampleQueries() []string {
	return []string{
		"rate(http_requests_total[5m])",
		"sum by (job) (up)",
		"histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))",
		"increase(http_requests_total[1h])",
		"avg(rate(cpu_usage_seconds_total[5m])) by (instance)",
	}
}

// BuildWithQuerier creates context with a specific querier.
func BuildPrometheusContext(ctx context.Context, config Config, querier storage.Querier) (*PrometheusContext, error) {
	builder := NewContextBuilder(config, querier)
	return builder.Build(ctx)
}

// BuildMinimalContext creates a minimal context without querying TSDB.
func BuildMinimalContext() *PrometheusContext {
	return &PrometheusContext{
		SampleQueries: []string{
			"rate(metric_name[5m])",
			"sum by (label) (metric_name)",
			"avg(metric_name)",
		},
		TSDBInfo: &TSDBInfo{
			Retention: "15d",
			MinTime:   time.Now().Add(-15 * 24 * time.Hour).Unix(),
			MaxTime:   time.Now().Unix(),
		},
	}
}
