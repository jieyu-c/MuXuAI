# OpenAI Chat Completions adapter

Implements `model.Model` using the official `github.com/openai/openai-go/v3` SDK.
The adapter delegates request execution and SSE decoding to the SDK.
This version supports text messages, function tools, refusal text and SSE streaming.
Images, audio, Responses API and JSON-schema output formats are outside this version.

```go
m, err := openai.New(openai.Config{
    BaseURL: "https://api.openai.com/v1",
    APIKey: os.Getenv("OPENAI_API_KEY"),
    Model: "your-model-id",
    Timeout: 2 * time.Minute,
    Capabilities: openai.Capabilities{
        Streaming: true,
        Tools: true,
        StreamUsage: true,
    },
}, nil)
// Handle err before using m.
```

BaseURL is the API root including any version prefix; `/chat/completions` is appended.
Capabilities default to disabled and should reflect the selected server/model.
A blank API key permits unauthenticated local servers. Never log configuration secrets.
An injected HTTP client is reused without modification. Config.Timeout covers the entire
request including streaming; zero adds no deadline beyond the client and caller context.

`Generate(ctx, req)` returns one complete response. `Stream(ctx, req)` returns
`iter.Seq2[model.StreamEvent, error]`. Each traversal starts a fresh request lazily.
Consume sequentially; do not mutate the request during traversal. `break` closes the
response body. Cancel ctx to interrupt blocked network reads. Errors are emitted once,
then iteration stops. No automatic retry or protocol fallback is performed.

Text and tool argument deltas are incremental. Tool calls are accumulated by index;
`EventCompleted` carries the complete response after SDK iteration finishes successfully and a finish reason has been received.
The SDK does not expose whether termination was `[DONE]` or a clean EOF.
EOF without a finish reason is an error, even if some text was already delivered. A length-limited
response retains `FinishReason == "length"`. Usage is nil when the server omits it.
Validate tool arguments against your schema before executing; the adapter never runs tools.

MaxOutputTokens maps to `max_completion_tokens` by default. Set TokenLimitField to
`max_tokens` only for servers requiring that legacy field. Unset optional parameters
are omitted; explicit zero temperature is preserved. Unsupported model parameters
are reported by the server rather than silently removed.

Use `errors.As(err, &apiError)` with `*openai.Error` to inspect HTTP status, request ID,
server code/type/message and raw SDK error JSON. `Unwrap` retains the SDK error. Error() deliberately excludes body
and message; explicitly logging those fields may expose sensitive input.

Protocol reference: https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create
