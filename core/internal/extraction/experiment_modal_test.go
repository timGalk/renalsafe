// Author: Tsimur Halkin
// Written with the help of Claude Code, an AI coding assistant by Anthropic.

package extraction

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"renalsafe/core/internal/domain"
	"strings"
	"testing"
)

const modalProtocol = "modal-chat-json-prompt-v1"

// modalProvider is available only to the model-comparison runner. It reuses the
// NVIDIA chat contract, prompt, evidence resolver and validator unchanged; only
// the endpoint, served model and generation settings differ per configured model.
type modalProvider struct {
	*NVIDIA
	endpoint string
	settings map[string]any
}

// Only these generation controls may be configured; streaming stays disabled.
var modalSettings = map[string]bool{"max_tokens": true, "reasoning_effort": true, "temperature": true, "top_p": true}

func newModalProvider(key, endpoint, model string, settings map[string]any) (*modalProvider, error) {
	if model == "" {
		return nil, fmt.Errorf("Modal served model ID is required")
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery ||
		u.Fragment != "" || u.RawPath != "" || u.Port() != "" || !modalHost(u.Host) {
		return nil, fmt.Errorf("Modal endpoint must be an HTTPS *.modal.direct, *.modal.run or api.modal.com URL")
	}
	switch strings.TrimSuffix(u.Path, "/") {
	case "", "/v1", "/v1/chat/completions":
		u.Path = "/v1/chat/completions"
	default:
		return nil, fmt.Errorf("Modal endpoint must end at the hostname, /v1, or /v1/chat/completions")
	}
	copied := map[string]any{"max_tokens": 10000}
	for name, value := range settings {
		if !modalSettings[name] {
			return nil, fmt.Errorf("unsupported Modal generation setting %q", name)
		}
		copied[name] = value
	}
	copied["stream"] = false
	base, err := NewNVIDIA(key, model)
	if err != nil {
		return nil, fmt.Errorf("invalid Modal API key or model configuration")
	}
	return &modalProvider{NVIDIA: base, endpoint: u.String(), settings: copied}, nil
}

func modalHost(host string) bool {
	if host == "api.modal.com" {
		return true
	}
	for _, suffix := range []string{".modal.direct", ".modal.run"} {
		if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
			return true
		}
	}
	return false
}

func (p *modalProvider) Name() string { return "modal" }

func (p *modalProvider) GenerationSettings() map[string]any {
	out := make(map[string]any, len(p.settings))
	for name, value := range p.settings {
		out[name] = value
	}
	return out
}

func (p *modalProvider) ManifestHash() string {
	return domain.Digest([]any{p.OpenAI.ManifestHash(), modalProtocol, p.endpoint, nvidiaJSONInstruction, p.GenerationSettings()})
}

func (p *modalProvider) Extract(ctx context.Context, input SourceInput) (ExtractionResult, error) {
	var result ExtractionResult
	prepared, err := prepareSource(input)
	if err != nil {
		return result, err
	}
	prepared, result.Retrieval = p.selectSource(ctx, prepared)
	source, err := json.Marshal(prepared)
	if err != nil || len(source) > MaxInputBytes {
		return result, fmt.Errorf("input exceeds extraction budget")
	}
	payload := p.completionPayload(Prompt, source, Schema())
	delete(payload, "reasoning_effort")
	for name, value := range p.settings {
		payload[name] = value
	}
	text, err := p.complete(ctx, p.endpoint, payload, &result)
	if err != nil {
		return ExtractionResult{}, err
	}
	result.Provider = p.Name()
	return finishExtraction(text, prepared, input, result)
}

func TestModalProviderContract(t *testing.T) {
	const model = "zai-org/GLM-5.3"
	p, err := newModalProvider("fixture-token", "https://renalsafe.us-west.modal.direct/v1", model, map[string]any{"reasoning_effort": "none", "max_tokens": 6000})
	if err != nil {
		t.Fatal(err)
	}
	input, fixtureOutput := fixture()
	raw := providerFixture(t, input, fixtureOutput)
	p.client.Transport = extractionTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "https://renalsafe.us-west.modal.direct/v1/chat/completions" ||
			req.Header.Get("Authorization") != "Bearer fixture-token" {
			t.Fatal("incorrect Modal request routing")
		}
		var payload map[string]any
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload["model"] != model || payload["reasoning_effort"] != "none" || payload["max_tokens"] != float64(6000) || payload["stream"] != false {
			t.Fatalf("unexpected Modal generation settings: %v", payload)
		}
		response := nvidiaResponse(raw)
		response["model"] = model
		return responseJSON(response), nil
	})
	result, err := p.Extract(t.Context(), input)
	if err != nil || result.Provider != "modal" || result.Model != model || result.Usage == nil || len(result.Output.Findings) == 0 {
		t.Fatalf("unexpected extraction result: %v", err)
	}
	if _, err := newModalProvider("fixture-token", "https://x.modal.run", model, map[string]any{"stream": true}); err == nil {
		t.Error("accepted a streaming override")
	}
	if _, err := newModalProvider("fixture-token", "https://x.modal.run", "", nil); err == nil {
		t.Error("accepted a missing served model")
	}
	for _, endpoint := range []string{
		"https://modal.direct.example.test", "https://www.example.test", "https://.modal.run",
		"http://experiment.modal.direct", "https://experiment.modal.direct/private",
		"https://user@experiment.modal.direct", "https://experiment.modal.direct?key=fixture",
	} {
		if _, err := newModalProvider("fixture-token", endpoint, model, nil); err == nil {
			t.Errorf("accepted unexpected endpoint %q", endpoint)
		}
	}
}
