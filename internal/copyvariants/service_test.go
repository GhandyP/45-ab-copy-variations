package copyvariants

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type generatorFunc func(context.Context, Brief) (Draft, error)

func (f generatorFunc) Generate(ctx context.Context, brief Brief) (Draft, error) {
	return f(ctx, brief)
}

func isZeroResult(result Result) bool {
	return result.Control == "" && result.Audience == "" && result.SuccessMetric == "" &&
		len(result.Variants) == 0 && result.Model == "" && result.Source == "" && result.Warning == ""
}

func TestServiceRunBuildsTrustedResult(t *testing.T) {
	brief := validBrief()
	brief.Control = "  Keep Exact CASE  "
	brief.Audience = " Audience, exactly "
	brief.SuccessMetric = " metric exactly "
	draft := validDraft()
	var gotContext context.Context
	var gotBrief Brief
	service := Service{
		Generator: generatorFunc(func(ctx context.Context, got Brief) (Draft, error) {
			gotContext, gotBrief = ctx, got
			return draft, nil
		}),
		Model:  "configured-model",
		Source: "live",
	}
	ctx := context.WithValue(context.Background(), struct{}{}, "propagated")

	result, err := service.Run(ctx, brief)
	if err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
	if gotContext != ctx {
		t.Errorf("generator context = %v, want original context", gotContext)
	}
	if !reflect.DeepEqual(gotBrief, brief) {
		t.Errorf("generator brief = %#v, want exact brief %#v", gotBrief, brief)
	}
	if result.Control != brief.Control || result.Audience != brief.Audience || result.SuccessMetric != brief.SuccessMetric {
		t.Errorf("Run() authoritative fields = (%q, %q, %q), want exact brief values (%q, %q, %q)",
			result.Control, result.Audience, result.SuccessMetric, brief.Control, brief.Audience, brief.SuccessMetric)
	}
	if result.Model != "configured-model" || result.Source != "live" {
		t.Errorf("Run() model/source = (%q, %q), want configured values", result.Model, result.Source)
	}
	if len(result.Variants) != len(draft.Variants) || result.Variants[0] != draft.Variants[0] || result.Variants[1] != draft.Variants[1] {
		t.Errorf("Run() variants = %#v, want draft variants %#v", result.Variants, draft.Variants)
	}
	const wantWarning = "Human review is required; hypotheses are not measured outcomes."
	if result.Warning != wantWarning {
		t.Errorf("Run() warning = %q, want %q", result.Warning, wantWarning)
	}
	if HumanReviewWarning != wantWarning {
		t.Errorf("HumanReviewWarning = %q, want %q", HumanReviewWarning, wantWarning)
	}
	if gotContext.Value(struct{}{}) != "propagated" {
		t.Errorf("original context value was not available to generator")
	}
}

func TestServiceRunValidatesBriefBeforeCallingGenerator(t *testing.T) {
	called := false
	service := Service{Generator: generatorFunc(func(context.Context, Brief) (Draft, error) {
		called = true
		return validDraft(), nil
	})}
	brief := validBrief()
	brief.Channel = "email_body"

	result, err := service.Run(context.Background(), brief)
	if !errors.Is(err, ErrInvalidBrief) {
		t.Fatalf("Run() error = %v, want errors.Is(ErrInvalidBrief)", err)
	}
	if called {
		t.Fatal("Run() called Generator for an invalid brief")
	}
	if !isZeroResult(result) {
		t.Errorf("Run() result on error = %#v, want zero Result", result)
	}
}

func TestServiceRunRejectsInvalidDraftWithoutPartialResult(t *testing.T) {
	draft := validDraft()
	draft.Variants[0].Copy = "Try our product today"
	service := Service{Generator: generatorFunc(func(context.Context, Brief) (Draft, error) {
		return draft, nil
	}), Model: "model", Source: "demo"}

	result, err := service.Run(context.Background(), validBrief())
	if !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("Run() error = %v, want errors.Is(ErrInvalidResponse)", err)
	}
	if !isZeroResult(result) {
		t.Errorf("Run() result on error = %#v, want zero Result", result)
	}
}

func TestServiceRunReturnsZeroResultForDuplicateCopies(t *testing.T) {
	cases := []struct {
		name   string
		second string
	}{
		{name: "exact repeated copy", second: "Discover something new"},
		{name: "case and Unicode whitespace normalized duplicate", second: "  dISCOVER\u2003\u00a0SOMETHING new  "},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			draft := validDraft()
			draft.Variants[1].Copy = tt.second
			service := Service{Generator: generatorFunc(func(context.Context, Brief) (Draft, error) {
				return draft, nil
			}), Model: "model", Source: "demo"}

			result, err := service.Run(context.Background(), validBrief())
			if !errors.Is(err, ErrInvalidResponse) {
				t.Fatalf("Run() error = %v, want errors.Is(ErrInvalidResponse)", err)
			}
			if !isZeroResult(result) {
				t.Errorf("Run() result on duplicate-copy error = %#v, want zero Result", result)
			}
		})
	}
}

func TestServiceRunSanitizesGeneratorErrors(t *testing.T) {
	const secret = "provider response SECRET body"
	service := Service{Generator: generatorFunc(func(context.Context, Brief) (Draft, error) {
		return Draft{}, errors.New(secret)
	})}

	result, err := service.Run(context.Background(), validBrief())
	if err == nil {
		t.Fatal("Run() error = nil, want a safe generation error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("Run() error leaked provider error: %q", err)
	}
	if !strings.Contains(err.Error(), "generation failed") {
		t.Errorf("Run() error = %q, want a safe generation failure message", err)
	}
	if !isZeroResult(result) {
		t.Errorf("Run() result on error = %#v, want zero Result", result)
	}
}

func TestServiceRunPreservesInvalidResponseClassificationSafely(t *testing.T) {
	const privateDetail = "private provider response detail"
	service := Service{Generator: generatorFunc(func(context.Context, Brief) (Draft, error) {
		return Draft{}, fmt.Errorf("%s: %w", privateDetail, ErrInvalidResponse)
	})}

	result, err := service.Run(context.Background(), validBrief())
	if !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("Run() error = %v, want errors.Is(ErrInvalidResponse)", err)
	}
	if strings.Contains(err.Error(), privateDetail) {
		t.Errorf("Run() error leaked provider detail: %q", err)
	}
	if !isZeroResult(result) {
		t.Errorf("Run() result on error = %#v, want zero Result", result)
	}
}

func TestServiceRunClassifiesContextErrorsSafely(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{name: "canceled", err: fmt.Errorf("private cancellation detail: %w", context.Canceled), want: context.Canceled},
		{name: "deadline", err: fmt.Errorf("private deadline detail: %w", context.DeadlineExceeded), want: context.DeadlineExceeded},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			service := Service{Generator: generatorFunc(func(context.Context, Brief) (Draft, error) {
				return Draft{}, tt.err
			})}
			result, err := service.Run(context.Background(), validBrief())
			if !errors.Is(err, tt.want) {
				t.Fatalf("Run() error = %v, want errors.Is(%v)", err, tt.want)
			}
			if strings.Contains(err.Error(), "private ") {
				t.Errorf("Run() error leaked underlying context detail: %q", err)
			}
			if !isZeroResult(result) {
				t.Errorf("Run() result on error = %#v, want zero Result", result)
			}
		})
	}
}

func TestServiceRunHandlesMissingGenerator(t *testing.T) {
	result, err := (Service{}).Run(context.Background(), validBrief())
	if err == nil {
		t.Fatal("Run() error = nil, want safe missing-generator error")
	}
	if !strings.Contains(err.Error(), "generation failed") {
		t.Errorf("Run() error = %q, want a safe generation failure message", err)
	}
	if !isZeroResult(result) {
		t.Errorf("Run() result on error = %#v, want zero Result", result)
	}
}
