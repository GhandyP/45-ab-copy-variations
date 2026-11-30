# Google ADK generation adapter

`internal/generation.NewADK(ctx, apiKey, model)` implements the
`copyvariants.Generator` interface using the pinned official
`google.golang.org/adk/v2` module. The adapter builds a Gemini model through
ADK's Gemini integration; it does not import the cookbook.

## Execution model

Each `Generate` call creates one Gemini model, one specialized `llmagent`, a
fresh in-memory session service/session, and an ADK `Runner`. A
`BeforeModelCallback` rejects any second agent model invocation before it can
reach the provider. The runner's final response is extracted after one
successful model call. No tools, external actions, application retries, or
substitute generators are configured. `NewADK` only validates and stores its
inputs; model construction and provider requests are deferred until `Generate`.

The GenAI client is explicitly configured with `BackendGeminiAPI` and an
`http.Client`; it does not inherit `GOOGLE_GENAI_USE_VERTEXAI`. The pinned
`google.golang.org/genai` v1.66.0 API documents no retry/max-attempt setting in
`ClientConfig` or `HTTPOptions`. Its client source defaults to a standard
`http.Client` when none is supplied. An offline test injects a `RoundTripper`
that returns HTTP 503 and observes exactly one request to the Gemini API host.
This verifies the pinned SDK does not retry that retryable HTTP status; it is
not a claim about every lower-level network failure mode.

The JSON-encoded brief is sent as user input, while the system instruction
treats its values as untrusted data and states the locale, tone, exact
`variant_count`, `max_characters` in Unicode code points, control distinction,
hypothesis, forbidden-term, and no-invented-claims requirements. The ADK
request also uses `application/json` and a response schema. These model
instructions are guidance, not semantic guarantees. Deterministic local
validators remain authoritative for count, length, control equivalence, and
forbidden terms; locale, tone, factuality, and legal or product-claim review
remain human responsibilities.

The adapter independently decodes exactly one JSON object with unknown fields
rejected. Model-authored fields outside `Draft` are not accepted as trusted
metadata. Invalid output returns `copyvariants.ErrInvalidResponse` without
including the provider response in the error. Provider, model-initialization,
and runner failures return a generic `ADK generation failed` error; provider
messages and request contents are not included. Context cancellation and
deadlines remain identifiable through `context.Canceled` and
`context.DeadlineExceeded`. The adapter adds no deadline of its own, so callers
must pass a bounded context. The CLI's documented 30-second timeout is one
example; the public API example below uses the same bound.

## API usage

The adapter does not load environment files or read environment variables.
Resolve configuration in the application and pass the key and model explicitly:

```go
import (
    "context"
    "os"
    "time"

    copyvariants "github.com/GhandyP/45-ab-copy-variations/internal/copyvariants"
    "github.com/GhandyP/45-ab-copy-variations/internal/generation"
)

func generate(brief copyvariants.Brief) (copyvariants.Draft, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    modelName := os.Getenv("ADK_MODEL")
    if modelName == "" {
        modelName = "gemini-2.5-flash"
    }
    generator, err := generation.NewADK(ctx, os.Getenv("GOOGLE_API_KEY"), modelName)
    if err != nil {
        return copyvariants.Draft{}, err
    }
    return generator.Generate(ctx, brief)
}
```

`brief` is a `copyvariants.Brief`; the generator returns a `copyvariants.Draft`
with model-authored variants only. Keep `GOOGLE_API_KEY` out of source control
and diagnostics. The API key is passed directly to the Gemini client and is
never included in adapter errors.

## Offline coverage and live calls

`go test ./internal/generation` injects a fake ADK `model.LLM` while exercising
the real `llmagent` and `Runner` path. Tests cover response extraction, explicit
system-instruction requirements, structured JSON configuration, malformed and
unknown-field responses, sanitized model errors, context cancellation,
deadlines, and constructor behavior. A separate offline transport test sends a
retryable 503 response through the pinned GenAI client and verifies one request
attempt and the direct Gemini API backend. These tests do not use credentials
or contact Gemini.

A live Gemini smoke test was not run. It requires a user-provided
`GOOGLE_API_KEY` and may incur provider charges; the offline fake-model tests are
not evidence of live account or model availability.
