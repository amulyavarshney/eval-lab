package langfuse

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Client wraps Langfuse Public API with lftrace fallback.
type Client struct {
	host      string
	publicKey string
	secretKey string
	http      *http.Client
}

// NewClient creates a Langfuse client from environment.
func NewClient() *Client {
	return &Client{
		host:      envOr("LANGFUSE_HOST", "https://cloud.langfuse.com"),
		publicKey: os.Getenv("LANGFUSE_PUBLIC_KEY"),
		secretKey: os.Getenv("LANGFUSE_SECRET_KEY"),
		http:      &http.Client{Timeout: 60 * time.Second},
	}
}

// Trace represents a Langfuse trace.
type Trace struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Input     any            `json:"input"`
	Output    any            `json:"output"`
	SessionID string         `json:"sessionId"`
	Metadata  map[string]any `json:"metadata"`
	Timestamp string         `json:"timestamp"`
}

// Observation represents a Langfuse observation.
type Observation struct {
	ID      string `json:"id"`
	TraceID string `json:"traceId"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Input   any    `json:"input"`
	Output  any    `json:"output"`
}

// FetchTrace retrieves a trace by ID using lftrace or API.
func (c *Client) FetchTrace(ctx context.Context, traceID string) (*Trace, []Observation, error) {
	obs, err := c.fetchViaLftrace(traceID)
	if err == nil && obs != nil {
		return c.parseLftraceOutput(obs, traceID)
	}
	return c.fetchViaAPI(ctx, traceID)
}

func (c *Client) fetchViaLftrace(traceID string) ([]byte, error) {
	cmd := exec.Command("lftrace", "observations", "get",
		"--filter", fmt.Sprintf(`[{"column":"traceId","type":"string","operator":"=","value":"%s"}]`, traceID),
		"--limit", "100")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("lftrace: %w: %s", err, stderr.String())
	}
	return extractJSON(stdout.Bytes()), nil
}

func extractJSON(data []byte) []byte {
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "[" {
			return []byte(strings.Join(lines[i:], "\n"))
		}
	}
	return data
}

func (c *Client) parseLftraceOutput(data []byte, traceID string) (*Trace, []Observation, error) {
	var observations []Observation
	if err := json.Unmarshal(data, &observations); err != nil {
		return nil, nil, err
	}
	trace := &Trace{ID: traceID}
	for _, obs := range observations {
		if obs.Type == "GENERATION" {
			if trace.Input == nil {
				trace.Input = obs.Input
			}
			trace.Output = obs.Output
		}
	}
	return trace, observations, nil
}

func (c *Client) fetchViaAPI(ctx context.Context, traceID string) (*Trace, []Observation, error) {
	if c.publicKey == "" || c.secretKey == "" {
		return nil, nil, fmt.Errorf("Langfuse credentials not configured; set LANGFUSE_PUBLIC_KEY and LANGFUSE_SECRET_KEY")
	}
	url := fmt.Sprintf("%s/api/public/traces/%s", strings.TrimRight(c.host, "/"), traceID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	req.SetBasicAuth(c.publicKey, c.secretKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, nil, fmt.Errorf("langfuse API error %d: %s", resp.StatusCode, string(body))
	}
	var trace Trace
	if err := json.Unmarshal(body, &trace); err != nil {
		return nil, nil, err
	}
	return &trace, nil, nil
}

// DatasetItem represents a Langfuse dataset item.
type DatasetItem struct {
	ID        string `json:"id"`
	Input     any    `json:"input"`
	Expected  any    `json:"expectedOutput"`
	Metadata  map[string]any `json:"metadata"`
}

// FetchDatasetItems imports dataset items via lftrace or API.
func (c *Client) FetchDatasetItems(ctx context.Context, datasetName string) ([]DatasetItem, error) {
	cmd := exec.CommandContext(ctx, "lftrace", "datasets", "items", "list",
		"--dataset-name", datasetName, "--limit", "100")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil {
		data := extractJSON(stdout.Bytes())
		var items []DatasetItem
		if json.Unmarshal(data, &items) == nil && len(items) > 0 {
			return items, nil
		}
	}
	return c.fetchDatasetViaAPI(ctx, datasetName)
}

func (c *Client) fetchDatasetViaAPI(ctx context.Context, datasetName string) ([]DatasetItem, error) {
	if c.publicKey == "" {
		return nil, fmt.Errorf("Langfuse credentials not configured")
	}
	url := fmt.Sprintf("%s/api/public/v2/datasets/%s/items", strings.TrimRight(c.host, "/"), datasetName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.publicKey, c.secretKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Data []DatasetItem `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Data, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// LoadFixtureTrace loads a trace from local JSON fixture (for CI).
func LoadFixtureTrace(path string) (*Trace, []Observation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var fixture struct {
		Trace         Trace         `json:"trace"`
		Observations  []Observation `json:"observations"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		return nil, nil, err
	}
	return &fixture.Trace, fixture.Observations, nil
}
