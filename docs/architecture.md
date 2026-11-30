# A single agent behind deterministic Go rules

The model proposes copy. Go owns the input contract, validation, authoritative metadata and decision to return a successful result.

## Data flow

```text
brief.json → CLI → ReadBrief / ValidateBrief
                        │
                        ▼
                    Service
                        │
                   Generator
                  /         \
         Google ADK         demo fixture
         one agent          no network
         one session
         Gemini
                  \         /
                   ValidateDraft
                        │
              trusted Result + warning
                        │
                   JSON stdout
```

## Boundaries

| Package | Responsibility | Dependencies |
|---|---|---|
| cmd/copyvariants | Signals, process exit, standard streams | CLI |
| internal/cli | Commands, file reads, configuration, timeout, exit codes | Domain, generation adapters |
| internal/copyvariants | Types, strict brief parsing, deterministic rules, orchestration | Standard library |
| internal/generation | ADK/Gemini integration and synthetic demo | Domain, official SDK |

The small `Generator` interface is the only domain-side integration seam. There is no database, dependency-injection framework, HTTP service, agent fleet or campaign adapter.

## Model boundary

Only `variants` crosses back from the model. The service copies control, audience and success metric from the validated input, never from model output. It checks copy/hypothesis presence, exact count, unique IDs, normalized duplicate wording, Unicode code-point limits and literal forbidden substrings.

The prompt describes language, tone and avoiding invented claims. These are instructions, not proof of semantic compliance. Neither JSON schema nor deterministic validation can establish that a claim is true or that copy will perform better.

An ADK session lasts for one generation. Nothing is stored between runs. The demo is a versioned synthetic response, explicitly labeled `source: demo`; it is never a fallback.

## Failure behavior

Input errors stop before creating a generator. Model errors, invalid responses, cancellation and timeout produce no JSON result. Provider errors and raw model responses are not printed because they may contain secrets or campaign content. The application adds no retry loops around generation or agent model invocations. The offline HTTP 503 test observes one request through the pinned GenAI client; it does not establish retry behavior for every lower-level network failure (see [ADK adapter details](adk.md)).

The CLI buffers JSON before writing. A failed output device can still receive a partial physical write: the no-partial-result guarantee concerns generation/validation failures, not an operating-system I/O failure.

## Privacy and cost

Real generation sends the supplied brief to the configured Gemini API. Use only content you are allowed to share with that provider. The API key stays in process configuration, not logs or output. A timeout bounds application waiting; it does not guarantee provider billing cancellation.

Offline tests and demo make no model calls. Dependency installation still requires network access unless Go's module cache is populated.

## Decisions and tradeoffs

- One email-subject channel keeps the contract understandable.
- One agent is sufficient; extra agents/tools would not solve a demonstrated need.
- Direct official ADK integration removes the former cookbook internal-package dependency.
- Fixtures and injected generators make CI deterministic and credential-free.
- Fixed dependency versions are reproducible; model availability and behavior remain provider-controlled.
- No persisted sessions, files written by the CLI, or experiment-launch capabilities.
- Public repository visibility is not a license grant; a license remains an owner decision.

See [domain rules](domain.md), [ADK adapter](adk.md), and the [ODD work log](../odd/tasks/standalone-copy-cli.md).
