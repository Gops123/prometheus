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
	"fmt"
	"os"
	"strings"
	"time"
)

// DefaultConfig returns the default LLM configuration.
func DefaultConfig() Config {
	return Config{
		Enabled:     false,
		Provider:    "openai",
		Model:       "gpt-4",
		Timeout:     30 * time.Second,
		MaxTokens:   2000,
		Temperature: 0.1,
		RateLimit: RateLimitConfig{
			RequestsPerMinute: 10,
			RequestsPerHour:   100,
		},
		Privacy: PrivacyConfig{
			SendMetricNames: true,
			SendLabelNames:  true,
			SendValues:      false,
			MaxMetrics:      1000,
			MaxLabels:       500,
		},
	}
}

// Config represents the LLM configuration.
type Config struct {
	// Enabled indicates if LLM support is enabled
	Enabled bool `yaml:"enabled"`

	// Provider type (openai, anthropic, azure, ollama)
	Provider string `yaml:"provider"`

	// APIKey for authentication (can reference env var)
	APIKey string `yaml:"api_key"`

	// APIEndpoint for custom endpoints
	APIEndpoint string `yaml:"api_endpoint,omitempty"`

	// Model to use
	Model string `yaml:"model"`

	// Timeout for LLM requests
	Timeout time.Duration `yaml:"timeout"`

	// MaxTokens limit for responses
	MaxTokens int `yaml:"max_tokens"`

	// Temperature for response randomness (0.0-1.0)
	Temperature float64 `yaml:"temperature"`

	// RateLimit configuration
	RateLimit RateLimitConfig `yaml:"rate_limit"`

	// Privacy controls
	Privacy PrivacyConfig `yaml:"privacy"`

	// ContextSettings controls what context is sent
	ContextSettings ContextConfig `yaml:"context"`
}

// RateLimitConfig defines rate limiting for LLM requests.
type RateLimitConfig struct {
	// RequestsPerMinute limits requests per minute
	RequestsPerMinute int `yaml:"requests_per_minute"`

	// RequestsPerHour limits requests per hour
	RequestsPerHour int `yaml:"requests_per_hour"`
}

// PrivacyConfig controls what data is sent to the LLM.
type PrivacyConfig struct {
	// SendMetricNames allows sending metric names
	SendMetricNames bool `yaml:"send_metric_names"`

	// SendLabelNames allows sending label names
	SendLabelNames bool `yaml:"send_label_names"`

	// SendValues allows sending actual metric values (not recommended)
	SendValues bool `yaml:"send_values"`

	// MaxMetrics limits number of metrics sent in context
	MaxMetrics int `yaml:"max_metrics"`

	// MaxLabels limits number of labels sent in context
	MaxLabels int `yaml:"max_labels"`
}

// ContextConfig controls what Prometheus context is included.
type ContextConfig struct {
	// IncludeMetrics includes metric names
	IncludeMetrics bool `yaml:"include_metrics"`

	// IncludeLabels includes label names
	IncludeLabels bool `yaml:"include_labels"`

	// IncludeRules includes alerting/recording rules
	IncludeRules bool `yaml:"include_rules"`

	// IncludeTSDBInfo includes TSDB statistics
	IncludeTSDBInfo bool `yaml:"include_tsdb_info"`
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (c *Config) UnmarshalYAML(unmarshal func(interface{}) error) error {
	*c = DefaultConfig()
	type plain Config
	if err := unmarshal((*plain)(c)); err != nil {
		return err
	}
	return c.Validate()
}

// Validate validates the LLM configuration.
func (c *Config) Validate() error {
	if !c.Enabled {
		return nil
	}

	// Validate provider
	validProviders := map[string]bool{
		"openai":    true,
		"anthropic": true,
		"azure":     true,
		"ollama":    true,
	}
	if !validProviders[strings.ToLower(c.Provider)] {
		return fmt.Errorf("unsupported LLM provider: %s", c.Provider)
	}

	// Resolve API key from environment if it's a reference
	if strings.HasPrefix(c.APIKey, "${") && strings.HasSuffix(c.APIKey, "}") {
		envVar := strings.TrimSuffix(strings.TrimPrefix(c.APIKey, "${"), "}")
		c.APIKey = os.Getenv(envVar)
	}

	// Validate API key for cloud providers
	if c.Provider != "ollama" && c.APIKey == "" {
		return fmt.Errorf("api_key is required for provider: %s", c.Provider)
	}

	// Validate model
	if c.Model == "" {
		return fmt.Errorf("model must be specified")
	}

	// Validate timeout
	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	// Validate temperature
	if c.Temperature < 0.0 || c.Temperature > 1.0 {
		return fmt.Errorf("temperature must be between 0.0 and 1.0")
	}

	// Validate max tokens
	if c.MaxTokens <= 0 {
		return fmt.Errorf("max_tokens must be positive")
	}

	// Validate rate limits
	if c.RateLimit.RequestsPerMinute < 0 {
		return fmt.Errorf("rate_limit.requests_per_minute must be non-negative")
	}
	if c.RateLimit.RequestsPerHour < 0 {
		return fmt.Errorf("rate_limit.requests_per_hour must be non-negative")
	}

	return nil
}

// GetAPIKey returns the resolved API key.
func (c *Config) GetAPIKey() string {
	return c.APIKey
}
