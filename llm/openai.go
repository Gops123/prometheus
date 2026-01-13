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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultOpenAIEndpoint = "https://api.openai.com/v1/chat/completions"
)

// OpenAIProvider implements the Provider interface for OpenAI.
type OpenAIProvider struct {
	config   Config
	client   *http.Client
	endpoint string
}

// NewOpenAIProvider creates a new OpenAI provider.
func NewOpenAIProvider(config Config) (*OpenAIProvider, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	endpoint := config.APIEndpoint
	if endpoint == "" {
		endpoint = defaultOpenAIEndpoint
	}

	return &OpenAIProvider{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
		endpoint: endpoint,
	}, nil
}

// Name returns the provider name.
func (p *OpenAIProvider) Name() string {
	return "openai"
}

// ValidateConfig validates the provider configuration.
func (p *OpenAIProvider) ValidateConfig() error {
	if p.config.APIKey == "" {
		return fmt.Errorf("OpenAI API key is required")
	}
	if p.config.Model == "" {
		return fmt.Errorf("OpenAI model must be specified")
	}
	return nil
}

// Chat sends a chat request to OpenAI.
func (p *OpenAIProvider) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// Build system prompt with Prometheus context
	messages := p.buildMessages(req)

	// Create OpenAI request
	openAIReq := openAIRequest{
		Model:       p.config.Model,
		Messages:    messages,
		Temperature: p.config.Temperature,
		MaxTokens:   p.config.MaxTokens,
	}

	if req.Temperature > 0 {
		openAIReq.Temperature = req.Temperature
	}
	if req.MaxTokens > 0 {
		openAIReq.MaxTokens = req.MaxTokens
	}

	// Marshal request
	body, err := json.Marshal(openAIReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.config.APIKey)

	// Send request
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAI API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	// Parse response
	var openAIResp openAIResponse
	if err := json.Unmarshal(respBody, &openAIResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(openAIResp.Choices) == 0 {
		return nil, fmt.Errorf("no response from OpenAI")
	}

	// Extract content and parse for PromQL
	content := openAIResp.Choices[0].Message.Content
	promqlQuery, explanation := extractPromQL(content)

	return &ChatResponse{
		Content:     content,
		PromQLQuery: promqlQuery,
		Explanation: explanation,
		TokensUsed:  openAIResp.Usage.TotalTokens,
		Provider:    "openai",
		Timestamp:   time.Now(),
	}, nil
}

// buildMessages constructs the message array with system prompt.
func (p *OpenAIProvider) buildMessages(req *ChatRequest) []openAIMessage {
	messages := []openAIMessage{
		{
			Role:    "system",
			Content: p.buildSystemPrompt(req.PrometheusContext),
		},
	}

	for _, msg := range req.Messages {
		messages = append(messages, openAIMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	return messages
}

// buildSystemPrompt creates the system prompt with Prometheus context.
func (p *OpenAIProvider) buildSystemPrompt(ctx *PrometheusContext) string {
	prompt := `You are a Prometheus expert assistant. Your role is to help users with:
1. Converting natural language questions into PromQL queries
2. Explaining PromQL queries in simple terms
3. Optimizing and debugging PromQL queries
4. Creating alerting and recording rules
5. Understanding Prometheus concepts and best practices

When generating PromQL queries:
- Wrap queries in triple backticks with 'promql' language tag
- Provide clear explanations
- Suggest improvements when relevant
- Consider time ranges and aggregation carefully
- Use appropriate functions (rate, increase, histogram_quantile, etc.)

`

	if ctx != nil {
		if len(ctx.MetricNames) > 0 {
			prompt += fmt.Sprintf("\nAvailable metrics (sample): %v\n", ctx.MetricNames[:min(20, len(ctx.MetricNames))])
		}
		if len(ctx.LabelNames) > 0 {
			prompt += fmt.Sprintf("Available labels (sample): %v\n", ctx.LabelNames[:min(20, len(ctx.LabelNames))])
		}
		if ctx.TSDBInfo != nil {
			prompt += fmt.Sprintf("\nTSDB Info: %d series, retention: %s\n",
				ctx.TSDBInfo.NumSeries, ctx.TSDBInfo.Retention)
		}
	}

	return prompt
}

// OpenAI API types
type openAIRequest struct {
	Model       string          `json:"model"`
	Messages    []openAIMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
	MaxTokens   int             `json:"max_tokens"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
