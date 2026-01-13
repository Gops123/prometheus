# Prometheus AI Assistant - Quick Start Guide

This guide will help you quickly set up and use the AI Assistant feature in Prometheus.

## Prerequisites

- Prometheus 3.9.1 or later
- An API key from a supported LLM provider (OpenAI, Anthropic, Azure, or Ollama)

## Step 1: Get an API Key

### Option A: OpenAI (Recommended for getting started)

1. Go to [https://platform.openai.com/api-keys](https://platform.openai.com/api-keys)
2. Create an account or sign in
3. Click "Create new secret key"
4. Copy the API key (starts with `sk-`)

### Option B: Ollama (Free, Local)

1. Install Ollama: [https://ollama.ai/download](https://ollama.ai/download)
2. Run: `ollama pull llama2`
3. Start Ollama: `ollama serve`
4. No API key needed!

## Step 2: Configure Prometheus

Add this to your `prometheus.yml`:

```yaml
# Basic LLM configuration with OpenAI
llm:
  enabled: true
  provider: "openai"
  api_key: "${OPENAI_API_KEY}"  # Will read from environment variable
  model: "gpt-4"
```

Or for Ollama (local):

```yaml
# LLM configuration with Ollama (local)
llm:
  enabled: true
  provider: "ollama"
  api_endpoint: "http://localhost:11434/api/chat"
  model: "llama2"
```

## Step 3: Set Environment Variable

For OpenAI:

```bash
export OPENAI_API_KEY="sk-your-api-key-here"
```

For Anthropic:

```bash
export ANTHROPIC_API_KEY="your-anthropic-key"
```

## Step 4: Start Prometheus

```bash
./prometheus --config.file=prometheus.yml
```

Look for this log message:
```
level=info msg="LLM support enabled" provider=openai
```

## Step 5: Access the AI Assistant

1. Open your browser to: `http://localhost:9090`
2. Click **"AI Assistant"** in the top navigation
3. Start asking questions!

## Example Questions to Try

### Basic Queries

**"Show me CPU usage for all nodes"**
```promql
rate(node_cpu_seconds_total{mode!="idle"}[5m])
```

**"What's my memory usage?"**
```promql
node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes
```

### Query Explanations

**"Explain this query: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))"**

The AI will explain that this calculates the 95th percentile of HTTP request durations.

### Alert Creation

**"Create an alert for disk usage above 85%"**

The AI will generate a complete alerting rule.

### Troubleshooting Help

**"Why is my rate() function showing NaN?"**

The AI will explain common causes and solutions.

## Using the Chat UI

### Features

- 💬 **Natural conversation**: Ask follow-up questions
- 📋 **Copy queries**: One-click copy for generated PromQL
- ▶️ **Execute directly**: Click play to run queries immediately
- 🗑️ **Clear history**: Start fresh conversations anytime

### Tips

1. **Be specific**: "CPU usage on production servers" vs "CPU"
2. **Ask follow-ups**: "Can you make it faster?" or "Show only high values"
3. **Request explanations**: "Why did you use rate() instead of increase()?"
4. **Get alternatives**: "What's another way to write this?"

## API Usage

You can also use the REST API directly:

```bash
curl -X POST http://localhost:9090/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Show me disk usage"
  }'
```

Response:
```json
{
  "status": "success",
  "data": {
    "conversation_id": "conv_1234567890",
    "response": {
      "content": "Here's a PromQL query for disk usage...",
      "promql_query": "100 - (node_filesystem_avail_bytes / node_filesystem_size_bytes * 100)",
      "explanation": "This calculates disk usage percentage...",
      "provider": "openai"
    }
  }
}
```

## Advanced Configuration

### Cost Control

Limit API usage to control costs:

```yaml
llm:
  rate_limit:
    requests_per_minute: 10
    requests_per_hour: 100
```

### Privacy Settings

Control what data is sent:

```yaml
llm:
  privacy:
    send_metric_names: true   # Include your metrics
    send_label_names: true    # Include your labels
    send_values: false        # Never send actual data
    max_metrics: 1000         # Limit context size
```

### Different Models

```yaml
# Faster and cheaper
llm:
  model: "gpt-3.5-turbo"

# More powerful
llm:
  model: "gpt-4-turbo"

# Claude (Anthropic)
llm:
  provider: "anthropic"
  model: "claude-3-opus-20240229"
```

## Monitoring

Check LLM usage with these metrics:

```promql
# Total requests
prometheus_llm_requests_total

# Request duration
rate(prometheus_llm_request_duration_seconds_sum[5m])

# Token usage
rate(prometheus_llm_tokens_used_total[5m])
```

## Troubleshooting

### "LLM support is not enabled"

✅ Check: `llm.enabled: true` in config
✅ Reload: `curl -X POST http://localhost:9090/-/reload`
✅ Logs: Look for errors in Prometheus logs

### "Rate limit exceeded"

✅ Wait a minute or increase limits:
```yaml
rate_limit:
  requests_per_minute: 20
```

### "Invalid API key"

✅ Check environment variable:
```bash
echo $OPENAI_API_KEY
```

✅ Verify key at provider's website

### High Costs

✅ Use GPT-3.5-turbo instead of GPT-4
✅ Lower max_tokens:
```yaml
max_tokens: 1000  # Instead of 2000
```

✅ Use Ollama for free local inference

## Cost Estimation

### OpenAI Pricing (approximate)

| Model | ~Cost per 100 requests |
|-------|------------------------|
| GPT-3.5-turbo | $0.10 - $0.30 |
| GPT-4 | $3.00 - $10.00 |
| GPT-4-turbo | $1.00 - $3.00 |

Typical usage: 10-50 requests/day = $1-10/month

### Free Alternatives

- **Ollama**: Completely free, runs locally
- **LM Studio**: Another free local option
- **OpenRouter**: Free tier available

## Next Steps

- 📖 Read the [full documentation](docs/configuration/llm.md)
- 🔧 Explore [advanced configuration](documentation/examples/prometheus-with-llm.yml)
- 💡 Check out [usage examples](llm/README.md)
- 🐛 [Report issues](https://github.com/prometheus/prometheus/issues)

## Security Best Practices

1. ✅ **Never commit API keys** to version control
2. ✅ **Use environment variables** for secrets
3. ✅ **Enable rate limiting** to prevent abuse
4. ✅ **Review privacy settings** for sensitive environments
5. ✅ **Consider Ollama** for maximum privacy

## Getting Help

- **Prometheus Community**: [https://prometheus.io/community/](https://prometheus.io/community/)
- **GitHub Issues**: [https://github.com/prometheus/prometheus/issues](https://github.com/prometheus/prometheus/issues)
- **Slack**: #prometheus on CNCF Slack

## Example Session

```
You: Hi! Can you help me monitor my Kubernetes cluster?

AI: Of course! I'd be happy to help you monitor your Kubernetes cluster 
    with Prometheus. What specific aspects would you like to monitor?
    - Pod CPU and memory usage
    - Node health and resources
    - Container restarts
    - Network metrics

You: Show me pods that are restarting frequently

AI: Here's a query to find pods with frequent restarts:

```promql
rate(kube_pod_container_status_restarts_total[15m]) > 0.1
```

This shows pods restarting more than once every 10 minutes.

[Copy Query] [Execute Query]

You: Can you make it an alert?

AI: Here's an alert rule for frequently restarting pods:

```yaml
- alert: PodRestartingFrequently
  expr: rate(kube_pod_container_status_restarts_total[15m]) > 0.1
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "Pod {{ $labels.pod }} is restarting frequently"
    description: "Pod has restarted {{ $value }} times in the last 15 minutes"
```

[Copy Rule]
```

Happy monitoring! 🚀
