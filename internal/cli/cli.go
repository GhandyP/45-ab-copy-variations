// Package cli implements the copyvariants command-line interface.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	cv "github.com/GhandyP/45-ab-copy-variations/internal/copyvariants"
	"github.com/GhandyP/45-ab-copy-variations/internal/generation"
)

const DefaultModel = "gemini-2.5-flash"
const defaultTimeout = 30 * time.Second
const usage = `Copy Variants — email subject-line hypotheses, not measured results.

Usage:
  copyvariants generate --brief PATH [--timeout 30s]
  copyvariants validate --brief PATH
  copyvariants demo
  copyvariants --help

Commands:
  generate  Generate and validate variants with Google ADK and Gemini.
  validate  Validate a JSON brief without credentials or network access.
  demo      Print a deterministic, explicitly simulated example offline.

Options:
  --brief PATH     Read a single JSON brief from PATH.
  --timeout D     Positive generation timeout (default 30s), including setup.
  --help          Show this help without reading files or credentials.

Environment (generate only):
  GOOGLE_API_KEY  Required Gemini API key; never printed.
  ADK_MODEL      Model identifier (default gemini-2.5-flash).

No .env file is loaded automatically. Output is JSON on stdout;
errors go to stderr. Exit codes: 0 success, 1 runtime error, 2 invalid input.
Review all generated copy before use. No campaigns are launched.
`

type dependencies struct {
	getenv       func(string) string
	open         func(string) (io.ReadCloser, error)
	newGenerator func(context.Context, string, string) (cv.Generator, error)
}

// Run executes a command without writing files or terminating the process.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return run(ctx, args, stdout, stderr, dependencies{
		getenv:       os.Getenv,
		open:         func(path string) (io.ReadCloser, error) { return os.Open(path) },
		newGenerator: generation.NewADK,
	})
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, deps dependencies) int {
	fail := func(code int, message string) int { fmt.Fprintln(stderr, "error: "+message); return code }
	if len(args) == 0 {
		return fail(2, "invalid usage; run --help")
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		if _, err := io.WriteString(stdout, usage); err != nil {
			return fail(1, "cannot write result")
		}
		return 0
	}
	command := args[0]
	if command != "generate" && command != "validate" && command != "demo" {
		return fail(2, "invalid usage; run --help")
	}
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		if _, err := io.WriteString(stdout, usage); err != nil {
			return fail(1, "cannot write result")
		}
		return 0
	}
	var result any
	if command == "demo" {
		if len(args) != 1 {
			return fail(2, "invalid usage; run --help")
		}
		brief := generation.DemoBrief()
		generated, err := (cv.Service{Generator: generation.Demo{}, Model: "fixture", Source: "demo"}).Run(ctx, brief)
		if err != nil {
			return fail(1, "generation failed; check configuration, connectivity, timeout, or response constraints")
		}
		result = generated
	} else {
		flags := flag.NewFlagSet(command, flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		var briefPath string
		flags.StringVar(&briefPath, "brief", "", "JSON brief path")
		var timeout time.Duration
		if command == "generate" {
			flags.DurationVar(&timeout, "timeout", defaultTimeout, "generation timeout")
		}
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || strings.TrimSpace(briefPath) == "" || (command == "generate" && timeout <= 0) {
			return fail(2, "invalid usage; run --help")
		}
		file, err := deps.open(briefPath)
		if err != nil {
			return fail(1, "cannot read brief")
		}
		brief, readErr := cv.ReadBrief(file)
		closeErr := file.Close()
		if readErr != nil {
			if errors.Is(readErr, cv.ErrInvalidBrief) {
				return fail(2, readErr.Error())
			}
			return fail(1, "cannot read brief")
		}
		if closeErr != nil {
			return fail(1, "cannot read brief")
		}
		if command == "validate" {
			result = struct {
				Valid bool `json:"valid"`
			}{true}
		} else {
			key := strings.TrimSpace(deps.getenv("GOOGLE_API_KEY"))
			if key == "" {
				return fail(1, "GOOGLE_API_KEY is required for generate")
			}
			model := strings.TrimSpace(deps.getenv("ADK_MODEL"))
			if model == "" {
				model = DefaultModel
			}
			callCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			generator, err := deps.newGenerator(callCtx, key, model)
			if err != nil {
				return fail(1, "generation failed; check configuration, connectivity, timeout, or response constraints")
			}
			generated, err := (cv.Service{Generator: generator, Model: model, Source: "real"}).Run(callCtx, brief)
			if err != nil {
				return fail(1, "generation failed; check configuration, connectivity, timeout, or response constraints")
			}
			result = generated
		}
	}
	// Buffer encoding so no unvalidated or partially encoded JSON reaches stdout.
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetIndent("", "  ")
	if command == "validate" {
		encoder.SetIndent("", "")
	}
	if err := encoder.Encode(result); err != nil {
		return fail(1, "cannot encode result")
	}
	if _, err := stdout.Write(encoded.Bytes()); err != nil {
		return fail(1, "cannot write result")
	}
	return 0
}
