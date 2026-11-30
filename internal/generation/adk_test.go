package generation

import (
	"context"
	"errors"
	"io"
	"iter"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	cv "github.com/GhandyP/45-ab-copy-variations/internal/copyvariants"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/genai"
)

const (
	testAPIKey  = "test-provider-key"
	testModelID = "gemini-test-model"
)

type fakeLLM struct {
	response string
	err      error
	wait     bool
	called   chan struct{}
	calls    atomic.Int32
	request  chan *model.LLMRequest
}

func newFakeLLM(response string) *fakeLLM {
	return &fakeLLM{
		response: response,
		called:   make(chan struct{}, 1),
		request:  make(chan *model.LLMRequest, 1),
	}
}

func (f *fakeLLM) Name() string { return testModelID }

func (f *fakeLLM) GenerateContent(ctx context.Context, request *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		f.calls.Add(1)
		select {
		case f.called <- struct{}{}:
		default:
		}
		select {
		case f.request <- request:
		default:
		}

		if f.wait {
			<-ctx.Done()
			yield(nil, ctx.Err())
			return
		}
		if f.err != nil {
			yield(nil, f.err)
			return
		}
		yield(&model.LLMResponse{
			Content: &genai.Content{
				Role:  "model",
				Parts: []*genai.Part{{Text: f.response}},
			},
			TurnComplete: true,
		}, nil)
	}
}

func newTestGenerator(t *testing.T, fake *fakeLLM) cv.Generator {
	t.Helper()
	generator, err := newADK(context.Background(), testAPIKey, testModelID,
		func(context.Context, string, string) (model.LLM, error) {
			return fake, nil
		})
	if err != nil {
		t.Fatal("newADK() returned an error")
	}
	return generator
}

func TestNewADKDefersModelConstruction(t *testing.T) {
	constructed := false
	_, err := newADK(context.Background(), testAPIKey, testModelID,
		func(context.Context, string, string) (model.LLM, error) {
			constructed = true
			return newFakeLLM(`{"variants":[]}`), nil
		})
	if err != nil {
		t.Fatalf("newADK() error = %v", err)
	}
	if constructed {
		t.Fatal("newADK constructed a model before Generate")
	}
}

func TestGenerateRunsADKAgentAndExtractsFinalDraft(t *testing.T) {
	fake := newFakeLLM(`{"variants":[{"id":"v1","copy":"A clear subject","hypothesis":"A clear promise earns attention"}]}`)
	generator := newTestGenerator(t, fake)
	brief := testBrief()

	draft, err := generator.Generate(context.Background(), brief)
	if err != nil {
		t.Fatalf("Generate() error = %v, model calls = %d", err, fake.calls.Load())
	}
	if len(draft.Variants) != 1 {
		t.Fatalf("Generate() variants = %#v, want one variant", draft.Variants)
	}
	if got := draft.Variants[0]; got.ID != "v1" || got.Copy != "A clear subject" || got.Hypothesis != "A clear promise earns attention" {
		t.Fatalf("Generate() variant = %#v", got)
	}
	if got := fake.calls.Load(); got != 1 {
		t.Fatalf("model calls = %d, want exactly one", got)
	}

	request := <-fake.request
	var prompt strings.Builder
	for _, content := range request.Contents {
		for _, part := range content.Parts {
			prompt.WriteString(part.Text)
		}
	}
	for _, want := range []string{brief.Audience, brief.Control, brief.SuccessMetric, "JSON"} {
		if !strings.Contains(prompt.String(), want) {
			t.Errorf("model prompt does not contain %q", want)
		}
	}
	if request.Config == nil || request.Config.ResponseMIMEType != "application/json" || request.Config.ResponseSchema == nil {
		t.Errorf("model request config = %#v, want JSON MIME type and response schema", request.Config)
	}
	if len(request.Tools) != 0 {
		t.Errorf("model request has tools: %#v", request.Tools)
	}
}

type unavailableRoundTripper struct {
	attempts atomic.Int32
	requests chan *http.Request
}

func (transport *unavailableRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	transport.attempts.Add(1)
	select {
	case transport.requests <- request:
	default:
	}
	return &http.Response{
		StatusCode: http.StatusServiceUnavailable,
		Status:     "503 Service Unavailable",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"error":{"code":503,"message":"test-only unavailable","status":"UNAVAILABLE"}}`)),
		Request:    request,
	}, nil
}

func TestGeminiTransportMakesOneAttemptOnRetryableStatus(t *testing.T) {
	t.Setenv("GOOGLE_GENAI_USE_VERTEXAI", "true")
	transport := &unavailableRoundTripper{requests: make(chan *http.Request, 2)}
	generator, err := newADK(context.Background(), testAPIKey, testModelID,
		func(ctx context.Context, apiKey, modelName string) (model.LLM, error) {
			return gemini.NewModel(ctx, modelName, geminiClientConfig(apiKey, &http.Client{
				Transport: transport,
			}))
		})
	if err != nil {
		t.Fatal("newADK() returned an error")
	}
	_, err = generator.Generate(context.Background(), testBrief())
	if err == nil {
		t.Fatal("Generate() succeeded after a retryable service failure")
	}
	if got := transport.attempts.Load(); got != 1 {
		t.Fatalf("HTTP attempts = %d, want exactly one", got)
	}
	request := <-transport.requests
	if request.URL.Host != "generativelanguage.googleapis.com" {
		t.Errorf("Gemini request host = %q, want direct Gemini API host", request.URL.Host)
	}
	if strings.Contains(err.Error(), "test-only unavailable") {
		t.Error("Generate() error exposed the transport response")
	}
}

func TestGeminiClientConfigExplicitlySelectsDirectBackend(t *testing.T) {
	config := geminiClientConfig(testAPIKey, nil)
	if config.Backend != genai.BackendGeminiAPI {
		t.Fatal("Gemini client config did not explicitly select the Gemini API backend")
	}
	if config.HTTPClient == nil {
		t.Fatal("Gemini client config did not explicitly provide an HTTP client")
	}
}

func TestSingleModelInvocationGuardBlocksSecondCall(t *testing.T) {
	guard := singleModelInvocationGuard()
	if _, err := guard(nil, nil); err != nil {
		t.Fatal("model invocation guard rejected the first call")
	}
	if _, err := guard(nil, nil); err == nil {
		t.Fatal("model invocation guard allowed a second call")
	}
}

func TestGenerateSystemInstructionStatesBriefConstraints(t *testing.T) {
	fake := newFakeLLM(`{"variants":[{"id":"v1","copy":"A clear subject","hypothesis":"A clear promise earns attention"}]}`)
	generator := newTestGenerator(t, fake)
	brief := testBrief()
	if _, err := generator.Generate(context.Background(), brief); err != nil {
		t.Fatal("Generate() returned an error")
	}

	request := <-fake.request
	instruction := systemInstruction(request)
	lowerInstruction := strings.ToLower(instruction)
	for _, requirement := range []string{
		"requested locale",
		"brand tone",
		"exactly variant_count",
		"max_characters",
		"unicode code points",
		"distinct from the control",
		"do not make it equivalent after normalizing case and whitespace",
		"include one concise hypothesis for each variant",
		"literal forbidden_terms, regardless of casing",
		"do not invent product claims",
		"untrusted data",
	} {
		if !strings.Contains(lowerInstruction, requirement) {
			t.Errorf("system instruction omits required constraint %q", requirement)
		}
	}
	if strings.Contains(instruction, brief.Audience) {
		t.Error("brief values were interpolated into the system instruction instead of remaining data")
	}
}

func systemInstruction(request *model.LLMRequest) string {
	if request == nil || request.Config == nil || request.Config.SystemInstruction == nil {
		return ""
	}
	var instruction strings.Builder
	for _, part := range request.Config.SystemInstruction.Parts {
		if part != nil {
			instruction.WriteString(part.Text)
		}
	}
	return instruction.String()
}

func TestGenerateRejectsNonStrictDraftJSON(t *testing.T) {
	tests := []struct {
		name     string
		response string
	}{
		{name: "malformed JSON", response: `{"variants":[`},
		{name: "unknown top-level metadata", response: `{"variants":[],"model":"untrusted"}`},
		{name: "unknown variant field", response: `{"variants":[{"id":"v1","copy":"x","hypothesis":"y","source":"untrusted"}]}`},
		{name: "second JSON value", response: `{"variants":[]} {"variants":[]}`},
		{name: "null instead of object", response: `null`},
		{name: "array instead of object", response: `[]`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			generator := newTestGenerator(t, newFakeLLM(test.response))
			_, err := generator.Generate(context.Background(), testBrief())
			if !errors.Is(err, cv.ErrInvalidResponse) {
				t.Fatal("Generate() did not classify the response as invalid")
			}
		})
	}
}

func TestGenerateSanitizesModelErrors(t *testing.T) {
	const providerError = "provider failure key=test-provider-key brief=private audience request=raw-response"
	fake := newFakeLLM("")
	fake.err = errors.New(providerError)
	generator := newTestGenerator(t, fake)

	_, err := generator.Generate(context.Background(), testBrief())
	if err == nil {
		t.Fatal("Generate() error = nil, want model error")
	}
	for _, secret := range []string{testAPIKey, "private audience", "raw-response", "provider failure"} {
		if strings.Contains(err.Error(), secret) {
			t.Error("Generate() error contains sensitive test data")
		}
	}
}

func TestGenerateSanitizesInvalidResponse(t *testing.T) {
	const response = `{"variants": ["private audience test-provider-key"]}`
	generator := newTestGenerator(t, newFakeLLM(response))

	_, err := generator.Generate(context.Background(), testBrief())
	if !errors.Is(err, cv.ErrInvalidResponse) {
		t.Fatal("Generate() did not classify the response as invalid")
	}
	for _, secret := range []string{testAPIKey, "private audience", response} {
		if strings.Contains(err.Error(), secret) {
			t.Error("Generate() error contains sensitive test data")
		}
	}
}

func TestGenerateHonorsCancellation(t *testing.T) {
	fake := newFakeLLM("")
	fake.wait = true
	generator := newTestGenerator(t, fake)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan error, 1)
	go func() {
		_, err := generator.Generate(ctx, testBrief())
		result <- err
	}()
	select {
	case <-fake.called:
	case <-time.After(2 * time.Second):
		t.Fatal("model was not called before cancellation")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Generate() error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Generate() did not return after cancellation")
	}
}

func TestGenerateHonorsDeadline(t *testing.T) {
	fake := newFakeLLM("")
	fake.wait = true
	generator := newTestGenerator(t, fake)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := generator.Generate(ctx, testBrief())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Generate() error = %v, want context.DeadlineExceeded", err)
	}
}

func TestNewADKDoesNotCallModel(t *testing.T) {
	generator, err := NewADK(context.Background(), testAPIKey, testModelID)
	if err != nil {
		t.Fatal("NewADK() returned an error")
	}
	if generator == nil {
		t.Fatal("NewADK() returned a nil generator")
	}
}

func testBrief() cv.Brief {
	return cv.Brief{
		Channel:       "email_subject",
		Locale:        "en-US",
		Audience:      "private audience",
		Objective:     "Invite readers to continue",
		Control:       "Continue learning",
		SuccessMetric: "open_rate",
		VariantCount:  2,
		MaxCharacters: 60,
		BrandRules:    cv.BrandRules{Tone: "clear and friendly"},
	}
}
