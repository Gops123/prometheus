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
	"time"
)

// Provider defines the interface for LLM providers.
type Provider interface {
	// Chat sends a message and returns the response.
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	
	// Name returns the provider name.
	Name() string
	
	// ValidateConfig validates the provider configuration.
	ValidateConfig() error
}

// ChatRequest represents a chat request to the LLM.
type ChatRequest struct {
	// Messages in the conversation history
	Messages []Message `json:"messages"`
	
	// PrometheusContext contains relevant Prometheus metadata
	PrometheusContext *PrometheusContext `json:"prometheus_context,omitempty"`
	
	// Temperature controls randomness (0.0-1.0)
	Temperature float64 `json:"temperature,omitempty"`
	
	// MaxTokens limits response length
	MaxTokens int `json:"max_tokens,omitempty"`
	
	// Stream indicates if response should be streamed
	Stream bool `json:"stream,omitempty"`
}

// ChatResponse represents a response from the LLM.
type ChatResponse struct {
	// Content is the main response text
	Content string `json:"content"`
	
	// PromQLQuery is the extracted PromQL query if present
	PromQLQuery string `json:"promql_query,omitempty"`
	
	// Explanation provides context about the query
	Explanation string `json:"explanation,omitempty"`
	
	// Suggestions for improvements or alternatives
	Suggestions []string `json:"suggestions,omitempty"`
	
	// TokensUsed indicates token consumption
	TokensUsed int `json:"tokens_used,omitempty"`
	
	// Provider that generated the response
	Provider string `json:"provider"`
	
	// Timestamp of the response
	Timestamp time.Time `json:"timestamp"`
}

// Message represents a single message in a conversation.
type Message struct {
	Role    string `json:"role"`    // "user", "assistant", or "system"
	Content string `json:"content"` // Message content
}

// PrometheusContext contains metadata about the Prometheus instance.
type PrometheusContext struct {
	// Available metric names
	MetricNames []string `json:"metric_names,omitempty"`
	
	// Available label names
	LabelNames []string `json:"label_names,omitempty"`
	
	// Sample queries for reference
	SampleQueries []string `json:"sample_queries,omitempty"`
	
	// Alerting rules if relevant
	AlertingRules []string `json:"alerting_rules,omitempty"`
	
	// Recording rules if relevant
	RecordingRules []string `json:"recording_rules,omitempty"`
	
	// TSDB information
	TSDBInfo *TSDBInfo `json:"tsdb_info,omitempty"`
}

// TSDBInfo contains time series database information.
type TSDBInfo struct {
	// Number of time series
	NumSeries int `json:"num_series"`
	
	// Oldest timestamp
	MinTime int64 `json:"min_time"`
	
	// Newest timestamp
	MaxTime int64 `json:"max_time"`
	
	// Retention period
	Retention string `json:"retention"`
}

// ProviderConfig is the base configuration for LLM providers.
type ProviderConfig struct {
	// Type of provider (openai, anthropic, azure, ollama, etc.)
	Type string `yaml:"type"`
	
	// APIKey for authentication
	APIKey string `yaml:"api_key"`
	
	// APIEndpoint for custom endpoints
	APIEndpoint string `yaml:"api_endpoint,omitempty"`
	
	// Model name to use
	Model string `yaml:"model"`
	
	// Timeout for requests
	Timeout time.Duration `yaml:"timeout"`
	
	// MaxTokens default limit
	MaxTokens int `yaml:"max_tokens"`
	
	// Temperature default (0.0-1.0)
	Temperature float64 `yaml:"temperature"`
	
	// Additional provider-specific options
	Options map[string]interface{} `yaml:"options,omitempty"`
}
