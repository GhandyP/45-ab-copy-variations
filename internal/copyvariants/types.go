// Package copyvariants defines the brief, generated variants, and validated output.
package copyvariants

import (
	"context"
	"errors"
)

var (
	ErrInvalidBrief    = errors.New("invalid brief")
	ErrInvalidResponse = errors.New("invalid response")
)

type BrandRules struct {
	Tone           string   `json:"tone"`
	ForbiddenTerms []string `json:"forbidden_terms"`
}

type Brief struct {
	Channel       string     `json:"channel"`
	Locale        string     `json:"locale"`
	Audience      string     `json:"audience"`
	Objective     string     `json:"objective"`
	Control       string     `json:"control"`
	SuccessMetric string     `json:"success_metric"`
	VariantCount  int        `json:"variant_count"`
	MaxCharacters int        `json:"max_characters"`
	BrandRules    BrandRules `json:"brand_rules"`
}

type Variant struct {
	ID         string `json:"id"`
	Copy       string `json:"copy"`
	Hypothesis string `json:"hypothesis"`
}

// Draft contains only model-authored fields. Trusted brief metadata is added locally.
type Draft struct {
	Variants []Variant `json:"variants"`
}

type Result struct {
	Control       string    `json:"control"`
	Audience      string    `json:"audience"`
	SuccessMetric string    `json:"success_metric"`
	Variants      []Variant `json:"variants"`
	Model         string    `json:"model"`
	Source        string    `json:"source"`
	Warning       string    `json:"warning"`
}

type Generator interface {
	Generate(context.Context, Brief) (Draft, error)
}
