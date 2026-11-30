package copyvariants

import (
	"errors"
	"strings"
	"testing"
)

type errorReader struct{ err error }

func (r errorReader) Read([]byte) (int, error) { return 0, r.err }

func TestReadBrief(t *testing.T) {
	validJSON := `{
		"channel":"email_subject",
		"locale":"en-US",
		"audience":"New customers",
		"objective":"Encourage a trial",
		"control":"Try our product today",
		"success_metric":"trial starts",
		"variant_count":2,
		"max_characters":40,
		"brand_rules":{"tone":"warm","forbidden_terms":[]}
	}`
	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid single object with whitespace", input: " \n" + validJSON + " \t\n"},
		{name: "unknown top-level field", input: `{"private_payload":"DO NOT ECHO"}`, wantErr: true},
		{name: "unknown nested field", input: `{"brand_rules":{"tone":"warm","private_payload":"DO NOT ECHO"}}`, wantErr: true},
		{name: "second JSON value", input: validJSON + ` {"channel":"email_subject"}`, wantErr: true},
		{name: "trailing non-JSON data", input: validJSON + ` trailing SECRET`, wantErr: true},
		{name: "malformed JSON", input: `{"channel":"SECRET`, wantErr: true},
		{name: "non-object JSON", input: `[]`, wantErr: true},
		{name: "null JSON", input: `null`, wantErr: true},
		{name: "ill-typed field", input: `{"channel":42}`, wantErr: true},
		{name: "valid JSON but invalid brief", input: `{}`, wantErr: true},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			brief, err := ReadBrief(strings.NewReader(tt.input))
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidBrief) {
					t.Fatalf("ReadBrief() error = %v, want errors.Is(ErrInvalidBrief)", err)
				}
				if strings.Contains(err.Error(), "DO NOT ECHO") || strings.Contains(err.Error(), "SECRET") {
					t.Errorf("ReadBrief() error leaked input data: %q", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ReadBrief() error = %v, want nil", err)
			}
			if brief.Channel != "email_subject" || brief.BrandRules.Tone != "warm" || brief.VariantCount != 2 {
				t.Errorf("ReadBrief() = %#v, want parsed brief", brief)
			}
		})
	}
}

func TestReadBriefRejectsReaderErrorsWithoutLeakingThem(t *testing.T) {
	const secret = "secret reader error detail"
	_, err := ReadBrief(errorReader{err: errors.New(secret)})
	if !errors.Is(err, ErrInvalidBrief) {
		t.Fatalf("ReadBrief() error = %v, want errors.Is(ErrInvalidBrief)", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("ReadBrief() error leaked reader error: %q", err)
	}
}

func TestReadBriefRejectsNilReader(t *testing.T) {
	_, err := ReadBrief(nil)
	if !errors.Is(err, ErrInvalidBrief) {
		t.Fatalf("ReadBrief(nil) error = %v, want errors.Is(ErrInvalidBrief)", err)
	}
}
