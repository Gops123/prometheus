# LLM Integration Architecture

## System Overview

```
┌──────────────────────────────────────────────────────────────┐
│                      Prometheus Server                        │
│                                                               │
│  ┌────────────────────────────────────────────────────────┐  │
│  │                     Web UI (React)                      │  │
│  │                                                          │  │
│  │  ┌─────────────────────────────────────────────────┐   │  │
│  │  │          Chat Component (ChatPage.tsx)          │   │  │
│  │  │                                                  │   │  │
│  │  │  • User input                                   │   │  │
│  │  │  • Message display                              │   │  │
│  │  │  • PromQL extraction                            │   │  │
│  │  │  • Query execution                              │   │  │
│  │  └──────────────────┬──────────────────────────────┘   │  │
│  └───────────────────────│───────────────────────────────┘  │
│                          │ HTTP                              │
│                          ↓                                    │
│  ┌─────────────────────────────────────────────────────────┐│
│  │              API v1 (web/api/v1/)                       ││
│  │                                                          ││
│  │  ┌─────────────────────────────────────────────────┐   ││
│  │  │         Chat Endpoints (api_llm.go)             │   ││
│  │  │                                                  │   ││
│  │  │  POST   /api/v1/chat                           │   ││
│  │  │  GET    /api/v1/chat/history                   │   ││
│  │  │  DELETE /api/v1/chat/history                   │   ││
│  │  │  POST   /api/v1/chat/validate                  │   ││
│  │  └──────────────────┬──────────────────────────────┘   ││
│  └─────────────────────│─────────────────────────────────┘│
│                        │                                    │
│                        ↓                                    │
│  ┌─────────────────────────────────────────────────────────┐│
│  │              LLM Manager (manager.go)                   ││
│  │                                                          ││
│  │  • Rate limiting                                        ││
│  │  • Conversation management                              ││
│  │  • Provider routing                                     ││
│  │  • Metrics collection                                   ││
│  │                                                          ││
│  │  ┌──────────────────────────────────────────────────┐  ││
│  │  │       Context Builder (context.go)               │  ││
│  │  │                                                   │  ││
│  │  │  • Query TSDB for metrics     ┌──────────────┐  │  ││
│  │  │  • Extract label names    ────→│     TSDB     │  │  ││
│  │  │  • Build sample queries        └──────────────┘  │  ││
│  │  │  • Apply privacy filters                        │  ││
│  │  └──────────────────────────────────────────────────┘  ││
│  └─────────────────────│─────────────────────────────────┘│
│                        │                                    │
└────────────────────────│────────────────────────────────────┘
                         │
                         ↓
        ┌────────────────────────────────────┐
        │      LLM Provider (provider.go)     │
        │                                     │
        │  ┌──────────────────────────────┐  │
        │  │   OpenAI (openai.go)         │  │
        │  │   • GPT-4                    │  │
        │  │   • GPT-3.5-turbo            │  │
        │  │   • API communication        │  │
        │  │   • Prompt engineering       │  │
        │  └──────────────┬───────────────┘  │
        │                 │                   │
        │  ┌──────────────┴───────────────┐  │
        │  │   Future Providers:          │  │
        │  │   • Anthropic (Claude)       │  │
        │  │   • Azure OpenAI             │  │
        │  │   • Ollama (local)           │  │
        │  └──────────────────────────────┘  │
        └────────────────┬───────────────────┘
                         │
                         ↓
             ┌───────────────────────┐
             │   External LLM API    │
             │   (OpenAI, etc.)      │
             └───────────────────────┘
```

## Request Flow

### 1. User Sends Message

```
User types: "Show me CPU usage"
     ↓
ChatPage.tsx captures input
     ↓
POST /api/v1/chat with JSON body:
{
  "conversation_id": "conv_123",
  "message": "Show me CPU usage"
}
```

### 2. API Processing

```
api_llm.go receives request
     ↓
Validates input
     ↓
Calls manager.Chat(ctx, convId, message)
     ↓
Returns JSON response
```

### 3. LLM Manager Processing

```
manager.go receives call
     ↓
Check rate limits
     ↓
Retrieve/create conversation
     ↓
Build Prometheus context
     │
     ├─→ Query TSDB for metric names
     ├─→ Extract label names
     ├─→ Apply privacy filters
     └─→ Create PrometheusContext
     ↓
Create ChatRequest with:
  - User message
  - Conversation history
  - PrometheusContext
  - Settings (temp, max_tokens)
     ↓
Route to appropriate provider
```

### 4. Provider Processing

```
openai.go receives ChatRequest
     ↓
Build system prompt with:
  - Base instructions
  - Prometheus context
  - Available metrics/labels
     ↓
Prepare API request:
{
  "model": "gpt-4",
  "messages": [
    {"role": "system", "content": "You are a Prometheus expert..."},
    {"role": "user", "content": "Show me CPU usage"}
  ],
  "temperature": 0.1
}
     ↓
HTTP POST to OpenAI API
     ↓
Receive response
     ↓
Extract PromQL from response
     ↓
Return ChatResponse with:
  - Content (full text)
  - PromQLQuery (extracted)
  - Explanation
  - TokensUsed
```

### 5. Response Processing

```
manager.go receives ChatResponse
     ↓
Record metrics:
  - Request count
  - Duration
  - Tokens used
     ↓
Update conversation history
     ↓
Return to API handler
     ↓
api_llm.go formats response
     ↓
Send JSON to client
```

### 6. UI Update

```
ChatPage.tsx receives response
     ↓
Add to messages array
     ↓
Extract PromQL query
     ↓
Render:
  - Message bubble
  - PromQL code block
  - Copy button
  - Execute button
     ↓
User can copy or execute query
```

## Data Flow Diagram

```
┌─────────────┐
│    User     │
└──────┬──────┘
       │ "Show CPU usage"
       ↓
┌──────────────────────────────────────────────────┐
│                    Chat UI                        │
│  Input: "Show CPU usage"                         │
│  Display: User message bubble                     │
└──────┬───────────────────────────────────────────┘
       │ HTTP POST
       ↓
┌──────────────────────────────────────────────────┐
│                API Endpoint                       │
│  Validate request                                │
│  Extract: conversation_id, message               │
└──────┬───────────────────────────────────────────┘
       │
       ↓
┌──────────────────────────────────────────────────┐
│               LLM Manager                         │
│  1. Check rate limits                            │
│  2. Get conversation history                     │
│  3. Build context:                               │
│     ┌─────────────────────────────────┐         │
│     │  Context Builder                │         │
│     │  • Query: SELECT __name__       │◄────────┼─→ TSDB
│     │  • Result: [node_cpu_seconds...]│         │
│     │  • Filter: privacy.max_metrics  │         │
│     └─────────────────────────────────┘         │
│  4. Create request                               │
└──────┬───────────────────────────────────────────┘
       │
       ↓
┌──────────────────────────────────────────────────┐
│             OpenAI Provider                       │
│  1. Build system prompt:                         │
│     "You are Prometheus expert..."               │
│     "Available metrics: [node_cpu_seconds...]"   │
│  2. Send to OpenAI:                              │
│     {messages: [...], model: "gpt-4"}           │
└──────┬───────────────────────────────────────────┘
       │
       ↓
┌──────────────────────────────────────────────────┐
│              OpenAI API                           │
│  Process with GPT-4                              │
│  Generate response                                │
└──────┬───────────────────────────────────────────┘
       │
       ↓
┌──────────────────────────────────────────────────┐
│             OpenAI Provider                       │
│  1. Parse response                               │
│  2. Extract PromQL:                              │
│     ```promql                                    │
│     rate(node_cpu_seconds_total[5m])            │
│     ```                                          │
│  3. Create ChatResponse                          │
└──────┬───────────────────────────────────────────┘
       │
       ↓
┌──────────────────────────────────────────────────┐
│               LLM Manager                         │
│  1. Record metrics                               │
│  2. Update conversation                          │
│  3. Return response                              │
└──────┬───────────────────────────────────────────┘
       │
       ↓
┌──────────────────────────────────────────────────┐
│                API Endpoint                       │
│  Format JSON response                            │
└──────┬───────────────────────────────────────────┘
       │ HTTP 200
       ↓
┌──────────────────────────────────────────────────┐
│                    Chat UI                        │
│  1. Display AI message                           │
│  2. Show PromQL code:                            │
│     rate(node_cpu_seconds_total[5m])            │
│  3. Add [Copy] [Execute] buttons                │
└──────┬───────────────────────────────────────────┘
       │
       ↓
┌─────────────┐
│    User     │
│  Sees query │
└─────────────┘
```

## Component Interactions

### Configuration Loading

```
prometheus.yml
     ↓
config.Load()
     ↓
config.LLMConfig.UnmarshalYAML()
     ↓
Validate:
  • Provider supported?
  • API key present?
  • Temperature in range?
     ↓
Store in config.Config struct
```

### Manager Initialization

```
main.go startup
     ↓
if cfg.LLMConfig.Enabled {
     ↓
  llm.NewManager(cfg, queryable)
     ↓
  Create provider based on type:
    • openai → NewOpenAIProvider()
    • anthropic → NewAnthropicProvider()
    • etc.
     ↓
  Initialize rate limiter
     ↓
  Start conversation manager
}
     ↓
Pass to API constructor
```

### Context Building

```
manager.Chat() called
     ↓
Build context:
     ↓
context.NewContextBuilder(config, querier)
     ↓
if privacy.send_metric_names:
  ↓
  querier.LabelValues(ctx, "__name__", nil)
  ↓
  Get all metric names
  ↓
  Sort and limit to privacy.max_metrics
     ↓
if privacy.send_label_names:
  ↓
  querier.LabelNames(ctx, nil)
  ↓
  Get all label names
  ↓
  Filter out __name__
  ↓
  Sort and limit to privacy.max_labels
     ↓
Add sample queries
     ↓
Return PrometheusContext
```

## State Management

### Conversation State

```
Manager.conversations map[string]*Conversation
     │
     ├─ "conv_123" → Conversation{
     │                  ID: "conv_123",
     │                  Messages: []Message{
     │                    {role: "user", content: "..."},
     │                    {role: "assistant", content: "..."}
     │                  },
     │                  CreatedAt: time.Time,
     │                  UpdatedAt: time.Time
     │                }
     │
     └─ "conv_456" → Conversation{...}
```

### Rate Limiter State

```
RateLimiter{
  minuteRequests: []time.Time{
    2026-01-13 10:00:15,
    2026-01-13 10:00:30,
    2026-01-13 10:00:45
  },
  hourRequests: []time.Time{...}
}
     ↓
Allow() checks:
  1. Remove old timestamps
  2. Count recent requests
  3. Compare to limits
  4. Add timestamp if allowed
```

## Metrics Flow

```
manager.Chat() called
     ↓
startTime = time.Now()
     ↓
provider.Chat()
     ↓
duration = time.Since(startTime)
     ↓
Update metrics:
  requestsTotal.WithLabelValues(provider, "success").Inc()
  requestDuration.WithLabelValues(provider).Observe(duration)
  tokensUsed.WithLabelValues(provider).Add(response.TokensUsed)
     ↓
Metrics exposed on /metrics endpoint
     ↓
Can be queried:
  - prometheus_llm_requests_total
  - prometheus_llm_request_duration_seconds
  - prometheus_llm_tokens_used_total
```

## Security Boundaries

```
┌─────────────────────────────────────────┐
│         Trusted Boundary                │
│                                         │
│  ┌────────────────────────────────┐    │
│  │    Prometheus Server            │    │
│  │    • Config with API keys       │    │
│  │    • TSDB with metrics          │    │
│  │    • Internal state             │    │
│  └────────────────────────────────┘    │
│                                         │
└─────────────┬───────────────────────────┘
              │ Privacy filter
              ↓
┌─────────────────────────────────────────┐
│      Data Sent to External LLM          │
│                                         │
│  ✓ User question                        │
│  ✓ Metric names (if enabled)           │
│  ✓ Label names (if enabled)            │
│  ✓ Sample queries                       │
│                                         │
│  ✗ Metric values (never)               │
│  ✗ Configuration secrets (never)       │
│  ✗ Internal IPs (never)                │
│  ✗ Alert content (never by default)    │
└─────────────────────────────────────────┘
```

## Extension Points

### Adding a New Provider

```
1. Implement Provider interface:
   type AnthropicProvider struct {
     config Config
     client *http.Client
   }

2. Implement methods:
   func (p *AnthropicProvider) Chat(...)
   func (p *AnthropicProvider) Name() string
   func (p *AnthropicProvider) ValidateConfig() error

3. Register in manager.go:
   switch config.Provider {
   case "anthropic":
       provider = NewAnthropicProvider(config)
   }

4. Add config validation
5. Add documentation
6. Add tests
```

### Adding New Context

```
1. Extend PrometheusContext:
   type PrometheusContext struct {
     // ... existing fields ...
     NewField []string `json:"new_field,omitempty"`
   }

2. Update ContextBuilder:
   func (cb *ContextBuilder) Build() {
     // ... existing code ...
     promCtx.NewField = cb.getNewField(ctx)
   }

3. Update privacy config if needed
4. Update system prompt to use new context
```

## Performance Characteristics

```
Component          | Latency        | Scaling
─────────────────────────────────────────────
Chat UI            | < 100ms       | Client-side
API Handler        | < 10ms        | Stateless
Rate Limiter       | < 1ms         | In-memory
Context Builder    | 10-100ms      | TSDB query
Provider Request   | 1-10s         | External API
Total User Latency | 1-10s         | LLM dominated
```

## Error Handling

```
User Request
     ↓
API Validation Error? → 400 Bad Request
     ↓ No
Rate Limit Hit? → 429 Too Many Requests
     ↓ No
Context Build Error? → Log warning, continue with minimal context
     ↓
Provider Request Error? → 500 Internal Server Error
     ↓ No
Response Parse Error? → 500 Internal Server Error
     ↓ No
Success → 200 OK
```
