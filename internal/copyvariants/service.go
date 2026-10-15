package copyvariants

import (
	"context"
	"errors"
	"fmt"
)

// HumanReviewWarning is shown with every result because hypotheses are not outcomes.
const HumanReviewWarning = "Human review is required; hypotheses are not measured outcomes."

var errGenerationFailed = errors.New("generation failed")

// Service validates briefs and drafts and attaches trusted result metadata.
type Service struct {
	Generator Generator
	Model     string
	Source    string
}

// Run generates and validates variants, returning no result when any step fails.
func (s Service) Run(ctx context.Context, brief Brief) (Result, error) {
	if err := ValidateBrief(brief); err != nil {
		return Result{}, err
	}
	if ctx == nil || s.Generator == nil {
		return Result{}, errGenerationFailed
	}

	draft, generationErr := s.Generator.Generate(ctx, brief)
	if generationErr != nil {
		if err := safeContextError(generationErr); err != nil {
			return Result{}, err
		}
		if err := safeContextError(ctx.Err()); err != nil {
			return Result{}, err
		}
		if errors.Is(generationErr, ErrInvalidResponse) {
			return Result{}, fmt.Errorf("%w: generated response is invalid", ErrInvalidResponse)
		}
		return Result{}, errGenerationFailed
	}
	if err := safeContextError(ctx.Err()); err != nil {
		return Result{}, err
	}
	if err := ValidateDraft(brief, draft); err != nil {
		return Result{}, err
	}

	return Result{
		Control:       brief.Control,
		Audience:      brief.Audience,
		SuccessMetric: brief.SuccessMetric,
		Variants:      draft.Variants,
		Model:         s.Model,
		Source:        s.Source,
		Warning:       HumanReviewWarning,
	}, nil
}

func safeContextError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return fmt.Errorf("generation canceled: %w", context.Canceled)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("generation deadline exceeded: %w", context.DeadlineExceeded)
	default:
		return nil
	}
}
