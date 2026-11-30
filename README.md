# Copy Variants

A small Go + Google ADK portfolio CLI for email subject-line variants and experiment hypotheses. It never launches or measures experiments.

## Development status

Implementation is tracked in [the ODD task document](odd/tasks/standalone-copy-cli.md). This first work unit creates the standalone module and shared data contracts; the executable, demo and ADK adapter follow in separate commits.

Requires Go 1.26.5 or later (Go can download a compatible toolchain automatically). Dependencies are pinned in `go.mod`; no dependency on the original cookbook's internal helper remains.

```bash
go test ./internal/copyvariants
```

No credentials are needed for domain tests. Do not commit API keys or local agent metadata. `.atl/` remains excluded.
