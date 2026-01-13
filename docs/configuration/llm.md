# LLM (AI Assistant) Configuration

Prometheus includes an integrated AI assistant powered by Large Language Models (LLMs) to help users with PromQL queries, metric exploration, and understanding monitoring data.

## Overview

The LLM integration allows you to:
- Convert natural language questions into PromQL queries
- Get explanations of existing PromQL queries
- Receive suggestions for query optimization
- Generate alerting and recording rules from descriptions
- Get help understanding Prometheus concepts

## Configuration

LLM support is configured in the main Prometheus configuration file (`prometheus.yml`):

```yaml
# LLM/AI Assistant configuration
llm:
  # Enable or disable LLM support (default: false)
  enabled: true
  
  # Provider type: openai, anthropic, azure, ollama
  provider: "openai"
  
  # API key for authentication
  # Supports environment variable references with ${VAR_NAME}
  api_key: "${OPENAI_API_KEY}"
  
  # Custom API endpoint (optional)
  # api_endpoint: "https://api.openai.com/v1/chat/completions"
  
  # Model to use
  model: "gpt-4"
  
  # Request timeout
  timeout: 30s
  
  # Maximum tokens in response
  max_tokens: 2000
  
  # Temperature for response randomness (0.0-1.0)
  # Lower values = more deterministic
  temperature: 0.1
  
  # Rate limiting configuration
  rate_limit:
    requests_per_minute: 10
    requests_per_hour: 100
  
  # Privacy controls - what data to send to LLM
  privacy:
    send_metric_names: true
    send_label_names: true
    send_values: false  # Don't send actual metric values
    max_metrics: 1000   # Limit metrics in context
    max_labels: 500     # Limit labels in context
```

## Supported Providers

### OpenAI

```yaml
llm:
  enabled: true
  provider: "openai"
  api_key: "${OPENAI_API_KEY}"
  model: "gpt-4"  # or "gpt-4-turbo", "gpt-3.5-turbo"
```

### Anthropic (Claude)

```yaml
llm:
  enabled: true
  provider: "anthropic"
  api_key: "${ANTHROPIC_API_KEY}"
  model: "claude-3-opus-20240229"
```

### Azure OpenAI

```yaml
llm:
  enabled: true
  provider: "azure"
  api_key: "${AZURE_OPENAI_API_KEY}"
  api_endpoint: "https://your-resource.openai.azure.com/openai/deployments/your-deployment/chat/completions?api-version=2023-05-15"
  model: "gpt-4"
```

### Ollama (Local/Self-hosted)

```yaml
llm:
  enabled: true
  provider: "ollama"
  api_endpoint: "http://localhost:11434/api/chat"
  model: "llama2"
  # No API key required for local Ollama
```

## Privacy and Security

### Privacy Controls

The `privacy` section allows you to control what data is sent to the LLM:

- `send_metric_names`: Include available metric names in context
- `send_label_names`: Include available label names in context
- `send_values`: Include actual metric values (NOT recommended for sensitive data)
- `max_metrics`: Limit number of metrics sent
- `max_labels`: Limit number of labels sent

**Important**: Actual metric values are never sent by default. Only metric/label names are shared to provide context for query generation.

### API Key Management

API keys should be stored as environment variables and referenced in the configuration:

```bash
# Set environment variable
export OPENAI_API_KEY="sk-your-api-key-here"

# Reference in prometheus.yml
llm:
  api_key: "${OPENAI_API_KEY}"
```

### Rate Limiting

Rate limits protect against excessive API costs:

```yaml
rate_limit:
  requests_per_minute: 10  # Max 10 requests per minute
  requests_per_hour: 100   # Max 100 requests per hour
```

## API Endpoints

When LLM support is enabled, the following API endpoints are available:

### POST `/api/v1/chat`

Send a message to the AI assistant.

**Request:**
```json
{
  "conversation_id": "optional-conversation-id",
  "message": "Show me CPU usage for all nodes"
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "conversation_id": "conv_1234567890",
    "response": {
      "content": "Here's a PromQL query for CPU usage...",
      "promql_query": "rate(node_cpu_seconds_total{mode!=\"idle\"}[5m])",
      "explanation": "This query calculates the CPU usage rate...",
      "tokens_used": 150,
      "provider": "openai",
      "timestamp": "2026-01-13T12:00:00Z"
    },
    "history": [...]
  }
}
```

### GET `/api/v1/chat/history`

Retrieve conversation history.

**Query Parameters:**
- `conversation_id`: ID of the conversation

### DELETE `/api/v1/chat/history`

Clear a conversation history.

**Query Parameters:**
- `conversation_id`: ID of the conversation to clear

### GET/POST `/api/v1/chat/validate`

Validate a PromQL query.

**Parameters:**
- `query`: The PromQL query to validate

## Usage Examples

### Natural Language to PromQL

**User:** "Show me memory usage above 80%"

**AI Response:**
```promql
(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) / node_memory_MemTotal_bytes > 0.8
```

### Query Explanation

**User:** "What does this query do? histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))"

**AI Response:** "This query calculates the 95th percentile (p95) of HTTP request durations over the last 5 minutes using histogram data..."

### Alert Rule Generation

**User:** "Create an alert for disk usage above 85%"

**AI Response:**
```yaml
groups:
- name: disk_alerts
  rules:
  - alert: HighDiskUsage
    expr: (node_filesystem_avail_bytes / node_filesystem_size_bytes) < 0.15
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "Disk usage above 85%"
      description: "{{ $labels.instance }} disk usage is {{ $value | humanizePercentage }}"
```

## Monitoring

The LLM integration exposes the following metrics:

- `prometheus_llm_requests_total`: Total number of LLM requests
- `prometheus_llm_request_duration_seconds`: Duration of LLM requests
- `prometheus_llm_tokens_used_total`: Total tokens consumed
- `prometheus_llm_rate_limit_hits_total`: Number of rate limit hits

## Best Practices

1. **Use environment variables** for API keys
2. **Set appropriate rate limits** to control costs
3. **Use lower temperature** (0.1-0.3) for more deterministic responses
4. **Enable only necessary privacy settings** for your use case
5. **Consider using local models** (Ollama) for sensitive environments
6. **Monitor token usage** to manage API costs

## Troubleshooting

### LLM Support Not Available

Check that:
- `llm.enabled: true` in configuration
- API key is set correctly
- Provider is supported
- Prometheus was reloaded after configuration change

### Rate Limit Errors

If you encounter rate limit errors:
- Increase `rate_limit.requests_per_minute` or `requests_per_hour`
- Check your LLM provider's rate limits
- Monitor `prometheus_llm_rate_limit_hits_total` metric

### High Token Usage

To reduce token consumption:
- Lower `privacy.max_metrics` and `privacy.max_labels`
- Use a smaller model
- Set lower `max_tokens` limit
- Clear conversation history periodically

## Cost Estimation

Typical token usage per request:
- Simple query: 200-500 tokens
- Query explanation: 300-800 tokens
- Complex rule generation: 500-1500 tokens

With OpenAI GPT-4:
- ~100 requests/day ≈ $3-5/month
- ~1000 requests/day ≈ $30-50/month

Consider using GPT-3.5-turbo or local models for cost savings.
