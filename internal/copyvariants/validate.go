package copyvariants

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateBrief checks the input contract without modifying any supplied values.
func ValidateBrief(brief Brief) error {
	required := []struct {
		field string
		value string
	}{
		{field: "channel", value: brief.Channel},
		{field: "locale", value: brief.Locale},
		{field: "audience", value: brief.Audience},
		{field: "objective", value: brief.Objective},
		{field: "control", value: brief.Control},
		{field: "success_metric", value: brief.SuccessMetric},
		{field: "brand_rules.tone", value: brief.BrandRules.Tone},
	}
	for _, field := range required {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%w: %s must not be blank", ErrInvalidBrief, field.field)
		}
	}
	if brief.Channel != "email_subject" {
		return fmt.Errorf("%w: channel must be email_subject", ErrInvalidBrief)
	}
	if brief.VariantCount < 2 || brief.VariantCount > 5 {
		return fmt.Errorf("%w: variant_count must be between 2 and 5", ErrInvalidBrief)
	}
	if brief.MaxCharacters <= 0 {
		return fmt.Errorf("%w: max_characters must be a positive integer", ErrInvalidBrief)
	}
	for _, term := range brief.BrandRules.ForbiddenTerms {
		if strings.TrimSpace(term) == "" {
			return fmt.Errorf("%w: brand_rules.forbidden_terms entries must not be blank", ErrInvalidBrief)
		}
	}
	return nil
}

// ValidateDraft checks generated variants against the validated brief.
func ValidateDraft(brief Brief, draft Draft) error {
	if err := ValidateBrief(brief); err != nil {
		return err
	}
	if len(draft.Variants) != brief.VariantCount {
		return fmt.Errorf("%w: variants count must equal variant_count", ErrInvalidResponse)
	}

	seenIDs := make(map[string]struct{}, len(draft.Variants))
	seenCopies := make(map[string]struct{}, len(draft.Variants))
	control := normalizeComparisonText(brief.Control)
	for _, variant := range draft.Variants {
		if strings.TrimSpace(variant.ID) == "" {
			return fmt.Errorf("%w: variants.id must not be blank", ErrInvalidResponse)
		}
		if _, exists := seenIDs[variant.ID]; exists {
			return fmt.Errorf("%w: variants.id values must be unique", ErrInvalidResponse)
		}
		seenIDs[variant.ID] = struct{}{}

		if strings.TrimSpace(variant.Copy) == "" {
			return fmt.Errorf("%w: variants.copy must not be blank", ErrInvalidResponse)
		}
		if strings.TrimSpace(variant.Hypothesis) == "" {
			return fmt.Errorf("%w: variants.hypothesis must not be blank", ErrInvalidResponse)
		}
		if utf8.RuneCountInString(variant.Copy) > brief.MaxCharacters {
			return fmt.Errorf("%w: variants.copy must not exceed max_characters code points", ErrInvalidResponse)
		}
		normalizedCopy := normalizeComparisonText(variant.Copy)
		if normalizedCopy == control {
			return fmt.Errorf("%w: variants.copy must not be equivalent to control after case and whitespace normalization", ErrInvalidResponse)
		}
		if _, exists := seenCopies[normalizedCopy]; exists {
			return fmt.Errorf("%w: variants.copy values must be unique after case and whitespace normalization", ErrInvalidResponse)
		}
		seenCopies[normalizedCopy] = struct{}{}

		foldedCopy := strings.ToLower(variant.Copy)
		for _, term := range brief.BrandRules.ForbiddenTerms {
			if strings.Contains(foldedCopy, strings.ToLower(term)) {
				return fmt.Errorf("%w: variants.copy must not contain brand_rules.forbidden_terms (literal, case-insensitive)", ErrInvalidResponse)
			}
		}
	}
	return nil
}

func normalizeComparisonText(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}
