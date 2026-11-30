# Copy Variants

**Turn a campaign brief into email subject-line variants and testable hypotheses.** A small Go CLI using Google's Agent Development Kit (ADK) and Gemini, with deterministic validation and an offline demo.

It does **not** run A/B tests, launch campaigns, measure conversions, or predict a winning variant.

## Try it without an API key

Requires Go **1.26.5 or later**. Standard Go toolchain selection can download a compatible toolchain when necessary.

```bash
git clone https://github.com/GhandyP/45-ab-copy-variations.git
cd 45-ab-copy-variations
go run ./cmd/copyvariants demo
go run ./cmd/copyvariants validate --brief examples/brief.json
```

The demo is synthetic, deterministic and explicitly labeled `"source": "demo"`. It is not a recorded or live Gemini response. No API credentials or model calls are needed. The first build may download Go dependencies.

## Input → output

[Example brief](examples/brief.json):

```json
{
  "channel": "email_subject",
  "locale": "es-AR",
  "audience": "Personas que comenzaron un curso de Go",
  "objective": "Invitar a retomar la siguiente lección",
  "control": "Continuá tu curso de Go",
  "success_metric": "email_open_rate",
  "variant_count": 3,
  "max_characters": 60,
  "brand_rules": {
    "tone": "Claro y cercano",
    "forbidden_terms": ["garantizado", "última oportunidad"]
  }
}
```

Each result contains `variants[{id, copy, hypothesis}]`, the unchanged control/audience/success metric, model, source (`real` or `demo`), and a human-review warning. See the [complete synthetic result](examples/result.json).

A hypothesis might say a question could increase opens. That is a proposal to test, **not evidence that opens increased**.

## Generate with Gemini

Obtain a Gemini API key from [Google AI Studio](https://aistudio.google.com/app/apikey), then export it in your shell. Do not paste a real key into committed files.

```bash
export GOOGLE_API_KEY="your-own-key"
export ADK_MODEL="gemini-2.5-flash"  # optional default
go run ./cmd/copyvariants generate --brief examples/brief.json --timeout 30s
```

The program does **not** load `.env` automatically. Environment configuration is documented here rather than in an environment example file. Model access, quota, pricing and availability depend on your Google account. Override `ADK_MODEL` if necessary.

Real generation sends the brief to Gemini and may incur charges. Avoid sensitive or unauthorized campaign data. A provider failure is reported as an error, never replaced with demo output. The application adds no retry loops around generation or agent model invocations. The adapter's offline HTTP 503 test observes one request, but does not establish retry behavior for every lower-level network failure; see [ADK adapter details](docs/adk.md).

## Command reference

```text
copyvariants generate --brief PATH [--timeout 30s]
copyvariants validate --brief PATH
copyvariants demo
copyvariants --help
```

| Behavior | Contract |
|---|---|
| Valid output | JSON on stdout; diagnostics on stderr |
| Exit 0 | Success |
| Exit 1 | File, configuration, provider, invalid-response or output error |
| Exit 2 | Invalid command usage or invalid brief |
| Timeout | Positive Go duration, e.g. 30s; generation default 30s |
| Files | Input is read-only; no sessions or results persisted |

Redirect successful JSON yourself if you want to save it. A shell redirect creates/truncates the destination independently of program success, so check the exit status. Build and run the binary to observe its exact exit codes; `go run` can wrap a nonzero process exit.

## Validation and limits

- One supported channel: `email_subject`.
- Between 2 and 5 variants; required strings must not be blank.
- A positive `max_characters`, counted as Unicode code points—not bytes or grapheme clusters.
- Exactly the requested count; nonblank, unique IDs; nonblank copy and hypotheses.
- Duplicate copy and copies equivalent to the control are rejected after lowercasing and collapsing whitespace.
- Forbidden terms use literal, case-insensitive substring matching—not whole-word, semantic or legal analysis.
- Strict JSON: unknown fields and extra JSON values are rejected.
- The model cannot replace the original control, audience or success metric.
- No JSON result is emitted when generation or validation fails.

Locale, tone, truthfulness and legal compliance are **not guaranteed** by these checks. Review all copy before use. A simulated or generated hypothesis is not an experiment result.

## How ADK is used

One specialized ADK agent receives the validated brief. A runner executes it with a fresh in-memory session, using Gemini. Its structured draft is decoded and validated by Go before trusted metadata is added.

There are no unnecessary tools or multiagent workflows. See [architecture](docs/architecture.md), [domain rules](docs/domain.md), and [adapter details](docs/adk.md).

## Build and test

```bash
go test ./...
go test -race ./...
go vet ./...
mkdir -p bin
go build -o bin/copyvariants ./cmd/copyvariants
bin/copyvariants --help
```

Tests use fixtures, injected generators and an offline model double. CI performs formatting, dependency verification, race tests, analysis, compilation and offline CLI checks **without a Gemini key or paid calls**.

On machines with a small `/tmp` tmpfs, subprocess tests may need a larger temporary filesystem:

```bash
mkdir -p .work/tmp
TMPDIR="$PWD/.work/tmp" go test ./...
```

`.work/` is ignored. This changes temporary output only for the command; no global settings or caches are deleted.

A live Gemini smoke test is separate: run `generate` with your own credentials and inspect its exit status and validated output. Offline tests do not prove current provider availability.

## Portfolio scope

This project demonstrates standalone Go packaging, direct ADK integration, model/application boundaries, deterministic validation, cancellation, CLI contracts and testable error handling.

Future work could add channels or explicit experiment configuration, but there is no frontend, database, audience assignment, analytics or campaign launch integration in v1.

Implementation evidence and local review slices are tracked in the [ODD work log](odd/tasks/standalone-copy-cli.md). Dependencies are pinned in `go.mod`/`go.sum`; model output remains nondeterministic.

## Licensing

No project license has been selected yet. Public visibility alone does not grant permission to reuse the code. Third-party dependencies retain their respective licenses.
