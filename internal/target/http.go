package target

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

// HTTPTarget calls an external agent HTTP API.
type HTTPTarget struct {
	name    string
	baseURL string
	headers map[string]string
	client  *http.Client
}

// NewHTTP creates an HTTP agent target.
func NewHTTP(cfg config.TargetConfig) *HTTPTarget {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 120 * time.Second
	}
	return &HTTPTarget{
		name:    "http",
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		headers: cfg.Headers,
		client:  &http.Client{Timeout: timeout},
	}
}

func (h *HTTPTarget) Name() string { return h.name }

func (h *HTTPTarget) RunTurn(ctx context.Context, req TurnRequest) (*TurnResponse, error) {
	return h.post(ctx, h.baseURL+"/v1/eval/turn", req)
}

func (h *HTTPTarget) RunSession(ctx context.Context, req SessionRequest) (*SessionResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, h.baseURL+"/v1/eval/session", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range h.headers {
		httpReq.Header.Set(k, v)
	}
	resp, err := h.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("target session error %d: %s", resp.StatusCode, string(data))
	}
	var result SessionResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (h *HTTPTarget) post(ctx context.Context, url string, payload any) (*TurnResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range h.headers {
		httpReq.Header.Set(k, v)
	}
	resp, err := h.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("target turn error %d: %s", resp.StatusCode, string(data))
	}
	var result TurnResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
