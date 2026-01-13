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
	"fmt"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/prometheus/storage"
)

var (
	requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "prometheus_llm_requests_total",
			Help: "Total number of LLM requests.",
		},
		[]string{"provider", "status"},
	)

	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "prometheus_llm_request_duration_seconds",
			Help:    "Duration of LLM requests in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"provider"},
	)

	tokensUsed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "prometheus_llm_tokens_used_total",
			Help: "Total number of tokens used by LLM.",
		},
		[]string{"provider"},
	)

	rateLimitHits = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "prometheus_llm_rate_limit_hits_total",
			Help: "Total number of rate limit hits.",
		},
		[]string{"limit_type"},
	)
)

func init() {
	prometheus.MustRegister(requestsTotal)
	prometheus.MustRegister(requestDuration)
	prometheus.MustRegister(tokensUsed)
	prometheus.MustRegister(rateLimitHits)
}

// Manager manages LLM providers and handles requests.
type Manager struct {
	config        Config
	provider      Provider
	contextGetter storage.Queryable

	// Rate limiting
	rateLimiter *RateLimiter

	// Conversation history (simple in-memory storage)
	conversations map[string]*Conversation
	convMutex     sync.RWMutex
}

// NewManager creates a new LLM manager.
func NewManager(config Config, queryable storage.Queryable) (*Manager, error) {
	if !config.Enabled {
		return nil, fmt.Errorf("LLM support is not enabled")
	}

	// Create provider
	var provider Provider
	var err error

	switch config.Provider {
	case "openai":
		provider, err = NewOpenAIProvider(config)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", config.Provider)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create provider: %w", err)
	}

	return &Manager{
		config:        config,
		provider:      provider,
		contextGetter: queryable,
		rateLimiter:   NewRateLimiter(config.RateLimit),
		conversations: make(map[string]*Conversation),
	}, nil
}

// Chat handles a chat request.
func (m *Manager) Chat(ctx context.Context, conversationID string, message string) (*ChatResponse, error) {
	// Check rate limits
	if !m.rateLimiter.Allow() {
		rateLimitHits.WithLabelValues("total").Inc()
		return nil, fmt.Errorf("rate limit exceeded")
	}

	// Get or create conversation
	conv := m.getOrCreateConversation(conversationID)

	// Add user message
	conv.AddMessage(Message{
		Role:    "user",
		Content: message,
	})

	// Build Prometheus context
	var promContext *PrometheusContext
	if m.contextGetter != nil {
		querier, err := m.contextGetter.Querier(time.Now().Add(-1*time.Hour).UnixMilli(), time.Now().UnixMilli())
		if err == nil {
			defer querier.Close()
			promContext, _ = BuildPrometheusContext(ctx, m.config, querier)
		}
	}

	if promContext == nil {
		promContext = BuildMinimalContext()
	}

	// Create chat request
	req := &ChatRequest{
		Messages:          conv.Messages,
		PrometheusContext: promContext,
		Temperature:       m.config.Temperature,
		MaxTokens:         m.config.MaxTokens,
	}

	// Track metrics
	startTime := time.Now()
	providerName := m.provider.Name()

	// Send request to provider
	resp, err := m.provider.Chat(ctx, req)
	duration := time.Since(startTime).Seconds()

	// Record metrics
	requestDuration.WithLabelValues(providerName).Observe(duration)

	if err != nil {
		requestsTotal.WithLabelValues(providerName, "error").Inc()
		return nil, fmt.Errorf("LLM request failed: %w", err)
	}

	requestsTotal.WithLabelValues(providerName, "success").Inc()
	tokensUsed.WithLabelValues(providerName).Add(float64(resp.TokensUsed))

	// Add assistant response to conversation
	conv.AddMessage(Message{
		Role:    "assistant",
		Content: resp.Content,
	})

	return resp, nil
}

// GetConversation retrieves a conversation by ID.
func (m *Manager) GetConversation(conversationID string) (*Conversation, bool) {
	m.convMutex.RLock()
	defer m.convMutex.RUnlock()

	conv, ok := m.conversations[conversationID]
	return conv, ok
}

// getOrCreateConversation gets or creates a conversation.
func (m *Manager) getOrCreateConversation(conversationID string) *Conversation {
	m.convMutex.Lock()
	defer m.convMutex.Unlock()

	conv, ok := m.conversations[conversationID]
	if !ok {
		conv = &Conversation{
			ID:        conversationID,
			Messages:  []Message{},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		m.conversations[conversationID] = conv
	}

	return conv
}

// ClearConversation removes a conversation.
func (m *Manager) ClearConversation(conversationID string) {
	m.convMutex.Lock()
	defer m.convMutex.Unlock()

	delete(m.conversations, conversationID)
}

// Conversation represents a chat conversation.
type Conversation struct {
	ID        string
	Messages  []Message
	CreatedAt time.Time
	UpdatedAt time.Time
	mutex     sync.Mutex
}

// AddMessage adds a message to the conversation.
func (c *Conversation) AddMessage(msg Message) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.Messages = append(c.Messages, msg)
	c.UpdatedAt = time.Now()

	// Keep only last 20 messages to avoid context overflow
	if len(c.Messages) > 20 {
		c.Messages = c.Messages[len(c.Messages)-20:]
	}
}

// RateLimiter implements simple rate limiting.
type RateLimiter struct {
	config         RateLimitConfig
	minuteRequests []time.Time
	hourRequests   []time.Time
	mutex          sync.Mutex
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(config RateLimitConfig) *RateLimiter {
	return &RateLimiter{
		config:         config,
		minuteRequests: []time.Time{},
		hourRequests:   []time.Time{},
	}
}

// Allow checks if a request is allowed under rate limits.
func (rl *RateLimiter) Allow() bool {
	if rl.config.RequestsPerMinute == 0 && rl.config.RequestsPerHour == 0 {
		return true // No rate limiting configured
	}

	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	oneMinuteAgo := now.Add(-1 * time.Minute)
	oneHourAgo := now.Add(-1 * time.Hour)

	// Clean old requests
	rl.minuteRequests = filterOldRequests(rl.minuteRequests, oneMinuteAgo)
	rl.hourRequests = filterOldRequests(rl.hourRequests, oneHourAgo)

	// Check limits
	if rl.config.RequestsPerMinute > 0 && len(rl.minuteRequests) >= rl.config.RequestsPerMinute {
		return false
	}

	if rl.config.RequestsPerHour > 0 && len(rl.hourRequests) >= rl.config.RequestsPerHour {
		return false
	}

	// Record request
	rl.minuteRequests = append(rl.minuteRequests, now)
	rl.hourRequests = append(rl.hourRequests, now)

	return true
}

// filterOldRequests removes requests older than the cutoff time.
func filterOldRequests(requests []time.Time, cutoff time.Time) []time.Time {
	var filtered []time.Time
	for _, t := range requests {
		if t.After(cutoff) {
			filtered = append(filtered, t)
		}
	}
	return filtered
}
