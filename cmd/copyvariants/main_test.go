package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise real process exit codes rather than go run's wrapper status.
func TestExecutableContracts(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and executes the public CLI")
	}
	binary := filepath.Join(t.TempDir(), "copyvariants")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	brief, err := filepath.Abs("../../examples/brief.json")
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(brief)
	if err != nil {
		t.Fatal(err)
	}
	invalid := filepath.Join(t.TempDir(), "invalid.json")
	const invalidInput = "{"
	if err := os.WriteFile(invalid, []byte(invalidInput), 0600); err != nil {
		t.Fatal(err)
	}
	demo, err := os.ReadFile("../../examples/result.json")
	if err != nil {
		t.Fatal(err)
	}
	environment := []string{}
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GOOGLE_API_KEY=") && !strings.HasPrefix(entry, "ADK_MODEL=") {
			environment = append(environment, entry)
		}
	}
	environment = append(environment, "GOOGLE_API_KEY=", "ADK_MODEL=")
	cases := []struct {
		name        string
		args        []string
		code        int
		out, errout string
		prefixError bool
	}{
		{name: "validate", args: []string{"validate", "--brief", brief}, out: "{\"valid\":true}\n"},
		{name: "demo", args: []string{"demo"}, out: string(demo)},
		{name: "no arguments", code: 2, errout: "error: invalid usage; run --help\n"},
		{name: "unknown command", args: []string{"unknown"}, code: 2, errout: "error: invalid usage; run --help\n"},
		{name: "invalid brief", args: []string{"validate", "--brief", invalid}, code: 2, errout: "error: invalid brief", prefixError: true},
		{name: "missing file", args: []string{"validate", "--brief", invalid + "-missing"}, code: 1, errout: "error: cannot read brief\n"},
		{name: "missing credentials", args: []string{"generate", "--brief", brief}, code: 1, errout: "error: GOOGLE_API_KEY is required for generate\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Env = environment
			var out, errout bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &errout
			runErr := cmd.Run()
			code := 0
			if runErr != nil {
				exit, ok := runErr.(*exec.ExitError)
				if !ok {
					t.Fatal(runErr)
				}
				code = exit.ExitCode()
			}
			if code != tc.code || out.String() != tc.out {
				t.Fatalf("exit=%d want=%d stdout=%q want=%q stderr=%q", code, tc.code, out.String(), tc.out, errout.String())
			}
			if tc.prefixError {
				if !strings.HasPrefix(errout.String(), tc.errout) {
					t.Fatalf("stderr=%q want prefix=%q", errout.String(), tc.errout)
				}
			} else if errout.String() != tc.errout {
				t.Fatalf("stderr=%q want=%q", errout.String(), tc.errout)
			}
			after, err := os.ReadFile(brief)
			if err != nil || !bytes.Equal(after, original) {
				t.Fatalf("valid input changed: %v", err)
			}
			after, err = os.ReadFile(invalid)
			if err != nil || string(after) != invalidInput {
				t.Fatalf("rejected input changed: %v", err)
			}
		})
	}
}
