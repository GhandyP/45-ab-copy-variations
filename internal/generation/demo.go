package generation

import (
	"context"
	_ "embed"
	"encoding/json"

	cv "github.com/GhandyP/45-ab-copy-variations/internal/copyvariants"
)

//go:embed demo_response.json
var demoResponse []byte

// Demo returns a synthetic, versioned fixture. It never contacts a model.
type Demo struct{}

func (Demo) Generate(ctx context.Context, _ cv.Brief) (cv.Draft, error) {
	if err := ctx.Err(); err != nil {
		return cv.Draft{}, err
	}
	var draft cv.Draft
	if err := json.Unmarshal(demoResponse, &draft); err != nil {
		return cv.Draft{}, err
	}
	return draft, nil
}

// DemoBrief is the fixed input paired with the synthetic demo response.
func DemoBrief() cv.Brief {
	return cv.Brief{
		Channel: "email_subject", Locale: "es-AR",
		Audience:  "Personas que comenzaron un curso de Go",
		Objective: "Invitar a retomar la siguiente lección",
		Control:   "Continuá tu curso de Go", SuccessMetric: "email_open_rate",
		VariantCount: 3, MaxCharacters: 60,
		BrandRules: cv.BrandRules{Tone: "Claro y cercano", ForbiddenTerms: []string{"garantizado", "última oportunidad"}},
	}
}
