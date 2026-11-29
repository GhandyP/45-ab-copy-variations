package copyvariants

import (
	"errors"
	"strings"
	"testing"
)

func validBrief() Brief {
	return Brief{
		Channel:       "email_subject",
		Locale:        "en-US",
		Audience:      "New customers",
		Objective:     "Encourage a trial",
		Control:       "Try our product today",
		SuccessMetric: "trial starts",
		VariantCount:  2,
		MaxCharacters: 40,
		BrandRules: BrandRules{
			Tone:           "warm",
			ForbiddenTerms: []string{"guaranteed"},
		},
	}
}

func validDraft() Draft {
	return Draft{Variants: []Variant{
		{ID: "v1", Copy: "Discover something new", Hypothesis: "A benefit-led subject may attract interest."},
		{ID: "v2", Copy: "Make room for better work", Hypothesis: "A direct promise may attract interest."},
	}}
}

func TestValidateBrief(t *testing.T) {
	base := validBrief()
	cases := []struct {
		name    string
		mutate  func(*Brief)
		wantErr bool
		field   string
	}{
		{name: "valid", mutate: func(*Brief) {}},
		{name: "upper variant count boundary", mutate: func(b *Brief) { b.VariantCount = 5 }},
		{name: "one character maximum", mutate: func(b *Brief) { b.MaxCharacters = 1 }},
		{name: "forbidden terms may be empty", mutate: func(b *Brief) { b.BrandRules.ForbiddenTerms = nil }},
		{name: "unsupported channel", mutate: func(b *Brief) { b.Channel = "email_body" }, wantErr: true, field: "channel"},
		{name: "empty channel", mutate: func(b *Brief) { b.Channel = "" }, wantErr: true, field: "channel"},
		{name: "channel whitespace", mutate: func(b *Brief) { b.Channel = " \t " }, wantErr: true, field: "channel"},
		{name: "empty locale", mutate: func(b *Brief) { b.Locale = "" }, wantErr: true, field: "locale"},
		{name: "empty audience", mutate: func(b *Brief) { b.Audience = "" }, wantErr: true, field: "audience"},
		{name: "empty objective", mutate: func(b *Brief) { b.Objective = "" }, wantErr: true, field: "objective"},
		{name: "empty control", mutate: func(b *Brief) { b.Control = "" }, wantErr: true, field: "control"},
		{name: "empty success metric", mutate: func(b *Brief) { b.SuccessMetric = "" }, wantErr: true, field: "success_metric"},
		{name: "empty tone", mutate: func(b *Brief) { b.BrandRules.Tone = "" }, wantErr: true, field: "brand_rules.tone"},
		{name: "locale whitespace", mutate: func(b *Brief) { b.Locale = " \t " }, wantErr: true, field: "locale"},
		{name: "audience whitespace", mutate: func(b *Brief) { b.Audience = "  " }, wantErr: true, field: "audience"},
		{name: "objective whitespace", mutate: func(b *Brief) { b.Objective = "\n" }, wantErr: true, field: "objective"},
		{name: "control whitespace", mutate: func(b *Brief) { b.Control = " \n " }, wantErr: true, field: "control"},
		{name: "success metric whitespace", mutate: func(b *Brief) { b.SuccessMetric = "\t" }, wantErr: true, field: "success_metric"},
		{name: "tone whitespace", mutate: func(b *Brief) { b.BrandRules.Tone = "  " }, wantErr: true, field: "brand_rules.tone"},
		{name: "too few variants", mutate: func(b *Brief) { b.VariantCount = 1 }, wantErr: true, field: "variant_count"},
		{name: "too many variants", mutate: func(b *Brief) { b.VariantCount = 6 }, wantErr: true, field: "variant_count"},
		{name: "zero maximum characters", mutate: func(b *Brief) { b.MaxCharacters = 0 }, wantErr: true, field: "max_characters"},
		{name: "negative maximum characters", mutate: func(b *Brief) { b.MaxCharacters = -1 }, wantErr: true, field: "max_characters"},
		{name: "blank forbidden term", mutate: func(b *Brief) { b.BrandRules.ForbiddenTerms = []string{"safe", " \t "} }, wantErr: true, field: "brand_rules.forbidden_terms"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			brief := base
			brief.BrandRules.ForbiddenTerms = append([]string(nil), base.BrandRules.ForbiddenTerms...)
			tt.mutate(&brief)
			err := ValidateBrief(brief)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidBrief) {
					t.Fatalf("ValidateBrief() error = %v, want errors.Is(ErrInvalidBrief)", err)
				}
				if !strings.Contains(err.Error(), tt.field) {
					t.Errorf("ValidateBrief() error = %q, want controlled field %q", err, tt.field)
				}
				if strings.Contains(err.Error(), brief.Audience) && tt.field != "audience" {
					t.Errorf("ValidateBrief() error leaked a brief value: %q", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateBrief() error = %v, want nil", err)
			}
		})
	}
}

func TestValidateDraft(t *testing.T) {
	baseBrief := validBrief()
	baseDraft := validDraft()
	cases := []struct {
		name        string
		mutateBrief func(*Brief)
		mutateDraft func(*Draft)
		wantErr     error
		field       string
	}{
		{name: "valid", mutateBrief: func(*Brief) {}, mutateDraft: func(*Draft) {}},
		{name: "valid upper variant count boundary", mutateBrief: func(b *Brief) { b.VariantCount = 5 }, mutateDraft: func(d *Draft) {
			d.Variants = append(d.Variants,
				Variant{ID: "v3", Copy: "A third copy", Hypothesis: "A third idea."},
				Variant{ID: "v4", Copy: "A fourth copy", Hypothesis: "A fourth idea."},
				Variant{ID: "v5", Copy: "A fifth copy", Hypothesis: "A fifth idea."},
			)
		}},
		{name: "too few variants", mutateBrief: func(*Brief) {}, mutateDraft: func(d *Draft) { d.Variants = d.Variants[:1] }, wantErr: ErrInvalidResponse, field: "variants"},
		{name: "too many variants", mutateBrief: func(b *Brief) { b.VariantCount = 2 }, mutateDraft: func(d *Draft) {
			d.Variants = append(d.Variants, Variant{ID: "v3", Copy: "A third copy", Hypothesis: "A third idea."})
		}, wantErr: ErrInvalidResponse, field: "variants"},
		{name: "blank ID", mutateBrief: func(*Brief) {}, mutateDraft: func(d *Draft) { d.Variants[0].ID = " \t " }, wantErr: ErrInvalidResponse, field: "id"},
		{name: "duplicate ID", mutateBrief: func(*Brief) {}, mutateDraft: func(d *Draft) { d.Variants[1].ID = d.Variants[0].ID }, wantErr: ErrInvalidResponse, field: "id"},
		{name: "blank copy", mutateBrief: func(*Brief) {}, mutateDraft: func(d *Draft) { d.Variants[0].Copy = " \n " }, wantErr: ErrInvalidResponse, field: "copy"},
		{name: "blank hypothesis", mutateBrief: func(*Brief) {}, mutateDraft: func(d *Draft) { d.Variants[0].Hypothesis = " \t " }, wantErr: ErrInvalidResponse, field: "hypothesis"},
		{name: "Unicode code point limit", mutateBrief: func(b *Brief) { b.MaxCharacters = 1 }, mutateDraft: func(d *Draft) { d.Variants[0].Copy = "é🙂" }, wantErr: ErrInvalidResponse, field: "copy"},
		{name: "Unicode at boundary", mutateBrief: func(b *Brief) { b.MaxCharacters = 2 }, mutateDraft: func(d *Draft) { d.Variants[0].Copy = "é🙂"; d.Variants[1].Copy = "ok" }},
		{name: "control equivalence ignores case and repeated spaces", mutateBrief: func(*Brief) {}, mutateDraft: func(d *Draft) { d.Variants[0].Copy = "  TRY   OUR PRODUCT TODAY " }, wantErr: ErrInvalidResponse, field: "copy"},
		{name: "forbidden term ignores case", mutateBrief: func(*Brief) {}, mutateDraft: func(d *Draft) { d.Variants[0].Copy = "This is GUARANTEED to work" }, wantErr: ErrInvalidResponse, field: "copy"},
		{name: "forbidden term is a literal substring", mutateBrief: func(b *Brief) { b.BrandRules.ForbiddenTerms = []string{"a.b"} }, mutateDraft: func(d *Draft) { d.Variants[0].Copy = "axb" }},
		{name: "forbidden literal is rejected", mutateBrief: func(b *Brief) { b.BrandRules.ForbiddenTerms = []string{"a.b"} }, mutateDraft: func(d *Draft) { d.Variants[0].Copy = "A.B" }, wantErr: ErrInvalidResponse, field: "copy"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			brief := baseBrief
			brief.BrandRules.ForbiddenTerms = append([]string(nil), baseBrief.BrandRules.ForbiddenTerms...)
			draft := baseDraft
			draft.Variants = append([]Variant(nil), baseDraft.Variants...)
			tt.mutateBrief(&brief)
			tt.mutateDraft(&draft)
			err := ValidateDraft(brief, draft)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateDraft() error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateDraft() error = %v, want errors.Is(%v)", err, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.field) {
				t.Errorf("ValidateDraft() error = %q, want controlled field %q", err, tt.field)
			}
			if strings.Contains(err.Error(), "GUARANTEED") || strings.Contains(err.Error(), "TRY   OUR") {
				t.Errorf("ValidateDraft() error leaked model content: %q", err)
			}
		})
	}
}

func TestValidateDraftRejectsDuplicateCopiesAfterNormalization(t *testing.T) {
	cases := []struct {
		name    string
		second  string
		wantErr bool
	}{
		{name: "exact repeated copy", second: "Discover something new", wantErr: true},
		{name: "case and Unicode whitespace normalized duplicate", second: "  dISCOVER\u2003\u00a0SOMETHING new  ", wantErr: true},
		{name: "distinct copy remains valid", second: "Make room for better work"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			draft := validDraft()
			draft.Variants[1].Copy = tt.second
			err := ValidateDraft(validBrief(), draft)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidResponse) {
					t.Fatalf("ValidateDraft() error = %v, want errors.Is(ErrInvalidResponse)", err)
				}
				if !strings.Contains(err.Error(), "variants.copy") {
					t.Errorf("ValidateDraft() error = %q, want controlled copy rule", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateDraft() error = %v, want nil for distinct copies", err)
			}
		})
	}
}

func TestValidateDraftRejectsInvalidBrief(t *testing.T) {
	brief := validBrief()
	brief.Locale = "  "
	err := ValidateDraft(brief, validDraft())
	if !errors.Is(err, ErrInvalidBrief) {
		t.Fatalf("ValidateDraft() error = %v, want errors.Is(ErrInvalidBrief)", err)
	}
	if errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("ValidateDraft() error = %v, should not classify an invalid brief as a response", err)
	}
}
