package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
)

// GeminiProvider implements Google Gemini generateContent API.
type GeminiProvider struct {
	name    string
	model   string
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewGemini creates a Gemini provider.
func NewGemini(pc config.ProviderConfig) (*GeminiProvider, error) {
	baseURL := pc.BaseURL
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com/v1beta"
	}
	timeout := pc.Timeout
	if timeout == 0 {
		timeout = 60 * time.Second
	}
	apiKey := pc.APIKey
	if apiKey == "" {
		apiKey = config.ResolveProviderAPIKey("GEMINI_API_KEY")
	}
	return &GeminiProvider{
		name:    pc.Name,
		model:   pc.Model,
		baseURL: baseURL,
		apiKey:  apiKey,
		client:  &http.Client{Timeout: timeout},
	}, nil
}

func (g *GeminiProvider) Name() string { return g.name }

func (g *GeminiProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	model := req.Model
	if model == "" {
		model = g.model
	}
	if model == "" {
		model = "gemini-1.5-flash"
	}
	var parts []map[string]string
	for _, m := range req.Messages {
		parts = append(parts, map[string]string{"text": m.Role + ": " + m.Content})
	}
	body := map[string]any{
		"contents": []map[string]any{
			{"parts": parts},
		},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", g.baseURL, model, g.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini error %d: %s", resp.StatusCode, string(respBody))
	}
	var result geminiResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}
	content := ""
	for _, c := range result.Candidates {
		for _, p := range c.Content.Parts {
			content += p.Text
		}
	}
	tokensIn := result.UsageMetadata.PromptTokenCount
	tokensOut := result.UsageMetadata.CandidatesTokenCount
	return &CompletionResponse{
		Content:   strings.TrimSpace(content),
		TokensIn:  tokensIn,
		TokensOut: tokensOut,
		LatencyMs: time.Since(start).Milliseconds(),
		Model:     model,
		Raw:       result,
	}, nil
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
}
