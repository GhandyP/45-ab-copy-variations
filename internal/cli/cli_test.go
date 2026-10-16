package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	cv "github.com/GhandyP/45-ab-copy-variations/internal/copyvariants"
)

const validBrief = `{"channel":"email_subject","locale":"es-AR","audience":"Go learners","objective":"Resume learning","control":"Continue your Go course","success_metric":"email_open_rate","variant_count":3,"max_characters":60,"brand_rules":{"tone":"Clear","forbidden_terms":["guaranteed"]}}`

type generatorFunc func(context.Context, cv.Brief) (cv.Draft, error)

func (f generatorFunc) Generate(ctx context.Context, b cv.Brief) (cv.Draft, error) { return f(ctx, b) }
func draft() cv.Draft {
	return cv.Draft{Variants: []cv.Variant{
		{ID: "v1", Copy: "Your next Go lesson awaits", Hypothesis: "A direct invitation may increase opens."},
		{ID: "v2", Copy: "Build your next Go skill", Hypothesis: "A skill focus may increase opens."},
		{ID: "v3", Copy: "Ready for another Go challenge?", Hypothesis: "A question may increase opens."},
	}}
}
func briefFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "brief.json")
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func execute(t *testing.T, args []string, deps dependencies) (int, string, string) {
	t.Helper()
	var out, errout bytes.Buffer
	code := run(context.Background(), args, &out, &errout, deps)
	return code, out.String(), errout.String()
}
func testDeps(calls *int, g cv.Generator) dependencies {
	return dependencies{getenv: func(name string) string {
		if name == "GOOGLE_API_KEY" {
			return "test-key"
		}
		return ""
	}, open: func(p string) (io.ReadCloser, error) { return os.Open(p) }, newGenerator: func(context.Context, string, string) (cv.Generator, error) { *calls++; return g, nil }}
}

func TestHelpAndUsage(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"help"}, {"generate", "--help"}, {"validate", "--help"}, {"demo", "--help"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, errout bytes.Buffer
			if code := Run(context.Background(), args, &out, &errout); code != 0 || errout.Len() != 0 {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errout.String())
			}
			for _, word := range []string{"generate", "validate", "demo", "--brief", "--timeout"} {
				if !strings.Contains(out.String(), word) {
					t.Errorf("help missing %s", word)
				}
			}
		})
	}
	for _, args := range [][]string{nil, {"unknown"}, {"generate"}, {"validate"}, {"demo", "extra"}, {"generate", "--unknown"}, {"validate", "--brief", "x", "extra"}, {"generate", "--brief", "x", "--timeout", "0s"}, {"generate", "--brief", "x", "--timeout", "garbage"}} {
		t.Run("invalid "+strings.Join(args, " "), func(t *testing.T) {
			calls := 0
			code, out, errout := execute(t, args, testDeps(&calls, nil))
			if code != 2 || out != "" || errout != "error: invalid usage; run --help\n" || calls != 0 {
				t.Fatalf("code=%d stdout=%q stderr=%q calls=%d", code, out, errout, calls)
			}
		})
	}
}

func TestValidateIsOffline(t *testing.T) {
	t.Setenv("GOOGLE_API_KEY", "")
	p := briefFile(t, validBrief)
	var out, errout bytes.Buffer
	code := Run(context.Background(), []string{"validate", "--brief", p}, &out, &errout)
	if code != 0 || out.String() != "{\"valid\":true}\n" || errout.Len() != 0 {
		t.Fatalf("%d %q %q", code, out.String(), errout.String())
	}
}

func TestRejectedBriefNeverCallsGenerator(t *testing.T) {
	cases := map[string]string{"bad JSON": "{", "trailing JSON": validBrief + ` {}`, "unknown field": strings.Replace(validBrief, `"channel"`, `"unknown"`, 1), "blank audience": strings.Replace(validBrief, "Go learners", "   ", 1), "wrong channel": strings.Replace(validBrief, "email_subject", "sms", 1), "too few": strings.Replace(validBrief, `"variant_count":3`, `"variant_count":1`, 1), "too many": strings.Replace(validBrief, `"variant_count":3`, `"variant_count":6`, 1)}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			p := briefFile(t, input)
			for _, cmd := range []string{"validate", "generate"} {
				calls := 0
				code, out, errout := execute(t, []string{cmd, "--brief", p}, testDeps(&calls, nil))
				if code != 2 || out != "" || !strings.HasPrefix(errout, "error: invalid brief") || calls != 0 {
					t.Fatalf("%s: %d %q %q calls=%d", cmd, code, out, errout, calls)
				}
				after, _ := os.ReadFile(p)
				if string(after) != input {
					t.Fatal("input was modified")
				}
			}
		})
	}
}

func TestMissingFileAndCredentials(t *testing.T) {
	calls := 0
	deps := testDeps(&calls, nil)
	code, out, errout := execute(t, []string{"validate", "--brief", filepath.Join(t.TempDir(), "absent")}, deps)
	if code != 1 || out != "" || errout != "error: cannot read brief\n" || calls != 0 {
		t.Fatalf("%d %q %q calls=%d", code, out, errout, calls)
	}
	deps.getenv = func(string) string { return "" }
	code, out, errout = execute(t, []string{"generate", "--brief", briefFile(t, validBrief)}, deps)
	if code != 1 || out != "" || errout != "error: GOOGLE_API_KEY is required for generate\n" || calls != 0 {
		t.Fatalf("%d %q %q calls=%d", code, out, errout, calls)
	}
}

func TestGenerateResultPreservesMetadata(t *testing.T) {
	calls := 0
	deps := testDeps(&calls, generatorFunc(func(context.Context, cv.Brief) (cv.Draft, error) { return draft(), nil }))
	deps.getenv = func(name string) string {
		if name == "ADK_MODEL" {
			return "chosen-model"
		}
		return "test-key"
	}
	code, out, errout := execute(t, []string{"generate", "--brief", briefFile(t, validBrief)}, deps)
	if code != 0 || errout != "" || calls != 1 {
		t.Fatalf("%d %q %q calls=%d", code, out, errout, calls)
	}
	var r cv.Result
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if r.Control != "Continue your Go course" || r.Audience != "Go learners" || r.SuccessMetric != "email_open_rate" || r.Model != "chosen-model" || r.Source != "real" || len(r.Variants) != 3 || r.Warning == "" {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestGenerateFailuresAreSafeAndHaveNoPartialOutput(t *testing.T) {
	for _, kind := range []string{"provider", "invalid response", "timeout", "constructor"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			g := generatorFunc(func(ctx context.Context, b cv.Brief) (cv.Draft, error) {
				switch kind {
				case "provider":
					return draft(), errors.New("SECRET-key brief contents")
				case "invalid response":
					d := draft()
					d.Variants[1].Copy = d.Variants[0].Copy
					return d, nil
				case "timeout":
					<-ctx.Done()
					return cv.Draft{}, ctx.Err()
				}
				return draft(), nil
			})
			deps := testDeps(&calls, g)
			if kind == "constructor" {
				deps.newGenerator = func(context.Context, string, string) (cv.Generator, error) {
					calls++
					return nil, errors.New("SECRET-key")
				}
			}
			args := []string{"generate", "--brief", briefFile(t, validBrief), "--timeout", "1ms"}
			code, out, errout := execute(t, args, deps)
			if code != 1 || out != "" || errout != "error: generation failed; check configuration, connectivity, timeout, or response constraints\n" || calls != 1 {
				t.Fatalf("%d %q %q calls=%d", code, out, errout, calls)
			}
		})
	}
}

func TestGenerateFixtureContracts(t *testing.T) {
	for _, tc := range []struct {
		name, file string
		wantCode   int
	}{
		{"valid fixture", "valid-response.json", 0},
		{"normalized duplicate fixture", "invalid-response.json", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "testdata", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			var response cv.Draft
			if err := json.Unmarshal(data, &response); err != nil {
				t.Fatal(err)
			}
			calls := 0
			deps := testDeps(&calls, generatorFunc(func(context.Context, cv.Brief) (cv.Draft, error) { return response, nil }))
			code, out, errout := execute(t, []string{"generate", "--brief", briefFile(t, validBrief)}, deps)
			if code != tc.wantCode || calls != 1 {
				t.Fatalf("exit=%d stdout=%q stderr=%q calls=%d", code, out, errout, calls)
			}
			if tc.wantCode == 0 {
				var result cv.Result
				if errout != "" || json.Unmarshal([]byte(out), &result) != nil || len(result.Variants) != 3 {
					t.Fatalf("stdout=%q stderr=%q", out, errout)
				}
			} else if out != "" || errout != "error: generation failed; check configuration, connectivity, timeout, or response constraints\n" {
				t.Fatalf("stdout=%q stderr=%q", out, errout)
			}
		})
	}
}

func TestDemoIsOfflineAndDeterministic(t *testing.T) {
	t.Setenv("GOOGLE_API_KEY", "")
	var first string
	for i := 0; i < 2; i++ {
		var out, errout bytes.Buffer
		code := Run(context.Background(), []string{"demo"}, &out, &errout)
		if code != 0 || errout.Len() != 0 {
			t.Fatalf("%d %q %q", code, out.String(), errout.String())
		}
		var r cv.Result
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if r.Source != "demo" || r.Model != "fixture" || len(r.Variants) != 3 || r.Warning == "" {
			t.Fatalf("%+v", r)
		}
		if i == 0 {
			first = out.String()
		} else if first != out.String() {
			t.Fatal("demo is not deterministic")
		}
	}
}

func TestCancellationAndOutputFailure(t *testing.T) {
	calls := 0
	deps := testDeps(&calls, generatorFunc(func(ctx context.Context, b cv.Brief) (cv.Draft, error) { <-ctx.Done(); return cv.Draft{}, ctx.Err() }))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out, errout bytes.Buffer
	code := run(ctx, []string{"generate", "--brief", briefFile(t, validBrief)}, &out, &errout, deps)
	if code != 1 || out.Len() != 0 {
		t.Fatalf("%d %q %q", code, out.String(), errout.String())
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	errout.Reset()
	if code := Run(ctx, []string{"demo"}, brokenWriter{}, &errout); code != 1 || errout.String() != "error: cannot write result\n" {
		t.Fatalf("%d %q", code, errout.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }
