# Prometheus LLM Integration

This package provides Large Language Model (LLM) integration for Prometheus, enabling AI-assisted query generation, explanation, and monitoring guidance.

## Architecture

```
┌──────────────┐
│   Web UI     │
│  (Chat UI)   │
└──────┬───────┘
       │ HTTP API
       ↓
┌──────────────┐
│ API Handler  │
│ (api/v1)     │
└──────┬───────┘
       │
       ↓
┌──────────────┐      ┌────────────────┐
│ LLM Manager  │─────→│ LLM Provider   │
└──────┬───────┘      │ (OpenAI/etc)   │
       │              └────────────────┘
       ↓
┌──────────────┐
│ Context      │
│ Builder      │
└──────┬───────┘
       │
       ↓
┌──────────────┐
│  TSDB        │
│  (Metrics)   │
└──────────────┘
```

## Components

### Provider Interface (`provider.go`)

Defines the interface that all LLM providers must implement:

```go
type Provider interface {
    Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
    Name() string
    ValidateConfig() error
}
```

### Providers

#### OpenAI Provider (`openai.go`)
- Supports GPT-4, GPT-3.5-turbo, and other OpenAI models
- Handles API authentication and rate limiting
- Extracts PromQL queries from responses

#### Future Providers
- Anthropic (Claude) - `anthropic.go` (TODO)
- Azure OpenAI - `azure.go` (TODO)
- Ollama (local) - `ollama.go` (TODO)

### Manager (`manager.go`)

The LLM Manager:
- Routes requests to appropriate provider
- Manages conversation history
- Implements rate limiting
- Tracks metrics (Prometheus metrics for LLM usage)
- Builds Prometheus context for queries

### Context Builder (`context.go`)

Builds context about the Prometheus instance:
- Available metric names
- Label names
- Sample queries
- TSDB statistics

This context helps the LLM provide more relevant and accurate responses.

### Configuration (`config.go`)

Configuration structure that integrates with Prometheus config system:
- Provider selection
- API credentials
- Privacy controls
- Rate limiting settings

## Usage

### Basic Setup

```go
import "github.com/prometheus/prometheus/llm"

// Create configuration
config := llm.Config{
    Enabled:     true,
    Provider:    "openai",
    APIKey:      os.Getenv("OPENAI_API_KEY"),
    Model:       "gpt-4",
    Temperature: 0.1,
}

// Create manager
manager, err := llm.NewManager(config, queryable)
if err != nil {
    log.Fatal(err)
}

// Send chat request
resp, err := manager.Chat(ctx, "conv_123", "Show me CPU usage")
if err != nil {
    log.Fatal(err)
}

fmt.Println(resp.Content)
if resp.PromQLQuery != "" {
    fmt.Println("Query:", resp.PromQLQuery)
}
```

### Integration with Prometheus

The LLM manager should be initialized in `cmd/prometheus/main.go`:

```go
// Initialize LLM manager if enabled
var llmManager *llm.Manager
if cfg.LLMConfig.Enabled {
    llmManager, err = llm.NewManager(cfg.LLMConfig, localStorage)
    if err != nil {
        level.Warn(logger).Log("msg", "Failed to initialize LLM", "err", err)
    } else {
        level.Info(logger).Log("msg", "LLM support enabled", "provider", cfg.LLMConfig.Provider)
    }
}
```

## Testing

### Unit Tests

Run tests for the LLM package:

```bash
go test ./llm/...
```

### Integration Tests

Test with actual LLM providers (requires API keys):

```bash
export OPENAI_API_KEY="your-key"
go test ./llm/... -tags=integration
```

### Mock Provider

For testing without API access:

```go
type MockProvider struct {
    responses []*llm.ChatResponse
}

func (m *MockProvider) Chat(ctx context.Context, req *llm.ChatRequest) (*llm.ChatResponse, error) {
    return m.responses[0], nil
}
```

## Metrics

The LLM integration exposes the following Prometheus metrics:

```promql
# Total requests
prometheus_llm_requests_total{provider="openai",status="success"}

# Request duration
prometheus_llm_request_duration_seconds{provider="openai"}

# Token usage
prometheus_llm_tokens_used_total{provider="openai"}

# Rate limit hits
prometheus_llm_rate_limit_hits_total{limit_type="minute"}
```

## Privacy and Security

### Data Sent to LLM

By default, only the following data is sent:
- User's question/message
- Metric names (configurable)
- Label names (configurable)
- Sample PromQL queries

**Never sent by default:**
- Actual metric values
- Time series data
- Server configuration details
- Alert definitions

### Configuring Privacy

```yaml
llm:
  privacy:
    send_metric_names: true   # Include metric names
    send_label_names: true    # Include label names
    send_values: false        # Never send actual values
    max_metrics: 1000         # Limit metrics in context
    max_labels: 500           # Limit labels in context
```

### API Key Security

API keys should:
- Be stored as environment variables
- Never be committed to version control
- Use secrets management in production (Vault, AWS Secrets Manager, etc.)

## Performance Considerations

### Rate Limiting

Rate limiting prevents excessive costs:

```go
rateLimiter := NewRateLimiter(RateLimitConfig{
    RequestsPerMinute: 10,
    RequestsPerHour: 100,
})
```

### Context Size

Larger context = more tokens = higher cost. Limit context size:

```yaml
privacy:
  max_metrics: 1000  # Reduce for lower costs
  max_labels: 500
```

### Conversation History

Long conversations consume more tokens. Conversations are automatically limited to the last 20 messages.

### Caching

Consider caching common queries (TODO):

```go
// Cache common patterns
cache := map[string]*ChatResponse{
    "show cpu usage": {...},
    "memory usage": {...},
}
```

## Future Enhancements

- [ ] Add Anthropic (Claude) provider
- [ ] Add Azure OpenAI provider
- [ ] Add Ollama for local/self-hosted models
- [ ] Implement response caching
- [ ] Add streaming responses
- [ ] Query validation before execution
- [ ] Query optimization suggestions
- [ ] Automatic alert rule generation UI
- [ ] Multi-turn conversation improvements
- [ ] Query history and favorites
- [ ] Export conversations

## Contributing

When adding new providers:

1. Implement the `Provider` interface
2. Add configuration options
3. Write unit tests
4. Update documentation
5. Add example configuration

## License

Apache License 2.0 - see LICENSE file for details.
