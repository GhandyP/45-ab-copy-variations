# Copy Variants: project status and handoff

**Snapshot:** local branch `feature/standalone-copy-cli` at `ef84b2b` (plus the ODD closure commit), based on `2ca5001`. The planned V1 is implemented, works offline, and has completed independent offline verification (T8) with zero blockers. The changes are committed locally and have not been pushed. Hosted GitHub Actions, delivery review for the full outgoing range, and an optional live Gemini smoke test remain outside local offline execution.

Use the [README](../README.md) to run the tool, the [architecture](architecture.md) to understand its boundaries, and the [ODD work log](../odd/tasks/standalone-copy-cli.md) for implementation history. This document summarizes the evidence and remaining external/delivery steps.

## What was built

The CLI accepts a campaign brief in JSON and returns variants for a single channel: email subject lines. Each variant contains an ID, subject copy, and a hypothesis someone can test. The program does not send email, run an experiment, collect metrics, or predict a winner. The generation path is:

```text
JSON brief → CLI → parse and validate brief → service
                                               │
                          ┌────────────────────┴────────────────────┐
                          ▼                                         ▼
             generate: ADK agent + Gemini                demo: synthetic fixture
                          └────────────────────┬────────────────────┘
                                               ▼
                                   validate generated draft
                                               ▼
                               add trusted metadata and warning
                                               ▼
                                         JSON to stdout
```

- **CLI contract:** `generate --brief PATH [--timeout 30s]` uses Gemini; `validate --brief PATH`, `demo`, and `--help` work without an API key or a model call. Results go to stdout, diagnostics to stderr. The compiled binary exits with `0` on success, `1` on an execution or invalid-response error, and `2` on incorrect usage or an invalid brief. Validation errors do not produce a partial JSON result; failed live generation never falls back to the demo.
- **Domain rules:** The brief supplies the locale, audience, objective, control, success metric, variant count, character limit, tone, and forbidden terms. The service enforces 2–5 variants, nonblank copy and hypotheses, unique IDs, and length measured in Unicode code points. It rejects duplicate copy and control equivalents after lowercasing and collapsing whitespace; forbidden terms use literal, case-insensitive substring matching. Unknown JSON fields and extra JSON values are rejected. Control, audience, and success metric are copied from validated input, not taken from model output. The result identifies its model and source and carries a human-review warning.
- **ADK integration:** The module depends directly on the official `google.golang.org/adk/v2` (`v2.2.0`) and GenAI (`v1.66.0`), not the cookbook. One specialized agent, one in-memory session per generation, and one ADK runner return a structured draft to Go. The adapter rejects a second agent model invocation and sanitizes provider errors. The offline HTTP 503 test observed one request; it does not prove every low-level network failure behaves the same way.
- **Configuration:** Go `1.26.5` or later. Only real generation needs `GOOGLE_API_KEY`. `ADK_MODEL` can override the default `gemini-2.5-flash`; the CLI generation timeout defaults to 30 seconds. There is no automatic `.env` loading. The owner chose README-only configuration and no `.env.example`. Real requests send the brief to Gemini and may incur charges; use synthetic data for a smoke test and keep credentials out of the repo and logs.

The Go rules check structure and wording constraints, not truthfulness, tone, legal compliance, or campaign performance. Humans still review the copy.

## Repository structure

| Path | Responsibility |
|---|---|
| [`cmd/copyvariants/`](../cmd/copyvariants) | Executable entry point, cancellation on signals, exit status, and process-level CLI tests. |
| [`internal/cli/`](../internal/cli) | Command parsing, file reads, generation configuration, timeout, stream handling, and command tests. |
| [`internal/copyvariants/`](../internal/copyvariants) | `Brief`, `Draft`, and `Result` contracts; strict parsing; deterministic validation; service; and tests. No ADK dependency in the domain. |
| [`internal/generation/`](../internal/generation) | Official ADK adapter, versioned synthetic demo fixture, and offline fake-model and transport tests. |
| [`examples/`](../examples) | `brief.json` to validate or use as live input, and `result.json` as the expected offline demo output. |
| [`testdata/`](../testdata) | Valid and invalid response fixtures used by tests; separate from the public examples. |
| [`go.mod`](../go.mod), [`go.sum`](../go.sum), [`.gitignore`](../.gitignore) | Module, Go minimum version, dependency versions and checksums, and exclusions for local files and build artifacts. |
| [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) | Credential-free formatting, dependency verification, race tests, vet, clean-checkout build, and offline CLI checks. |
| [`README.md`](../README.md), [`docs/`](.) | Quickstart, configuration, [architecture](architecture.md), [domain rules](domain.md), [ADK details](adk.md), and this handoff. |
| [`odd/tasks/standalone-copy-cli.md`](../odd/tasks/standalone-copy-cli.md) | Approved scope, work units, decisions, and verification log. The uncommitted local tracking edits were excluded from the CI fix commit. |

No additional package or service is required for V1. Other channels, a frontend, storage, analytics, campaign delivery, and additional agents were not part of the approved scope. No license was selected; that remains an owner decision, not an implementation task.

## What was verified

| Task | Status | Evidence and limits |
|---|---|---|
| **T1 — Standalone module and contracts** | Done | Scoped scaffold verification passed at `2a4d5aa`. |
| **T2 — Domain validation and service** | Done with an accepted verification gap | The `b4104b6` and `7534353` changes passed test-first and race checks. The independent domain verifier produced no verdict; the owner accepted continuing without it. |
| **T3 — CLI and offline demo** | Done locally | `0f8100a` added the executable, example input/output, and tests for exit codes and streams. Local process-level and Go suite checks passed. |
| **T4 — Google ADK integration** | Done locally | `6d28444` passed offline agent, runner, cancellation, sanitized-error, and HTTP 503 checks. No live Gemini API call was made. |
| **T5 — Documentation, examples, and CI** | Done locally | On a fresh snapshot of the source and workflow later committed as `1ff7839`, both Go suites passed (4 packages each), along with vet, build, help, and brief validation. Demo output matched `examples/result.json` byte for byte. Formatting, module verification, and documentation/example checks also passed locally. GitHub-hosted CI was not run. |
| **T6 — Native CI review** | Approved and acknowledged | Native review closed for `0f8100a..1ff7839`. An initial preparation timeout did not create a review; the later run completed. It left three informational findings and no required correction. This does not approve the whole feature branch. |
| **T7 — Configuration example alternative** | Done | Configuration is documented in the README instead of creating `.env.example`, per the owner's decision. |
| **T8 — Independent review of the remaining scope** | Done (offline) | Independent read-only verifier inspected `7534353..1ff7839` and `1ff7839..ef84b2b` at HEAD `ef84b2b` with zero blockers. Verified `gofmt -l .`, CI `gofmt` exit-code propagation (exit `0`/`1`/`2`), `go mod verify`, `go vet ./...`, `go test -count=1 ./...`, `go test -race -count=1 ./...`, binary build, and public CLI probes (`--help`, `validate`, byte-identical `demo`, invalid usage/brief exit `2`, missing-key `generate` exit `1` without demo fallback). Verdicts: `S1`–`S4` and `S7` PASS; `S5`–`S6` PASS locally (live Gemini and hosted CI remain unverified offline). Parent spot check (`go test -count=1 ./...` and `go vet ./...`) passed. |
| **CI formatting follow-up** | Committed & verified | `ef84b2b` fixes the non-blocking `gofmt` finding: a formatter exit of `2` with only stderr used to yield a successful CI step. Scoped native review closed and independent verification under T8 confirmed exit `2` propagates, clean input exits `0`, and unformatted input fails non-zero. |

## What remains (external / delivery only)

1. **Resolve delivery review before pushing.** The outgoing branch compared with `origin/main` was assessed as high risk by native review (29+ paths and 2,600+ changed lines). Agree on reviewable delivery units (chained branches under `feature-branch-chain`) and confirm them through any delivery control before pushing. The intended remote target is `origin/feature/standalone-copy-cli` (or the chained slice branches); no push, PR, or merge was performed, and `main` was not modified.
2. **Observe GitHub Actions after an authorized push.** The workflow is defined, and the corresponding shell checks have local and independent offline evidence. A successful hosted run is separate evidence. Record its run URL and commit rather than treating the local run as proof that GitHub CI passed.
3. **Run a live Gemini smoke test if claiming live compatibility.** Use the README command with an authorized account and a synthetic brief. Check that generation exits successfully, returns valid JSON labeled `real`, and does not expose secrets or raw provider errors. Until then, real model access, account quota, and provider availability remain unverified.

## Local commit sequence

| Commit | Work unit |
|---|---|
| `2a4d5aa` | Standalone Go module and shared contracts. |
| `b4104b6` | Brief and draft validation. |
| `7534353` | Generation service and trusted result metadata. |
| `6d28444` | Official Google ADK adapter and offline tests. |
| `0f8100a` | CLI, deterministic demo, examples, and user documentation. |
| `ffcd7d8` | Credential-free CI checks. |
| `1ff7839` | Clean-checkout build fix and documentation clarification. |
| `ef84b2b` | CI formatting step now propagates formatter failures. |
