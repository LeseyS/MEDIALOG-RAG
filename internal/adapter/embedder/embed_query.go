package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	embedPath           = "embed"
	errorDetailMaxBytes = 4096
)

type embedRequest struct {
	Texts []string `json:"texts"`
}

type embedResponse struct {
	Model     string      `json:"model"`
	Dimension int         `json:"dimension"`
	Vectors   [][]float32 `json:"vectors"`
}

func (e *Embedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	endpoint, err := url.JoinPath(e.cfg.URL, embedPath)
	if err != nil {
		return nil, fmt.Errorf("build embedder url: %w", err)
	}

	body, err := json.Marshal(embedRequest{Texts: []string{text}})
	if err != nil {
		return nil, fmt.Errorf("marshal embed request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create embed request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call embedder: %w", err)
	}

	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		detail := errorDetail(resp.Body)
		if detail == "" {
			return nil, fmt.Errorf("embedder status %d", resp.StatusCode)
		}

		return nil, fmt.Errorf("embedder status %d: %s", resp.StatusCode, detail)
	}

	var response embedResponse

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode embed response: %w", err)
	}

	if len(response.Vectors) != 1 {
		return nil, fmt.Errorf("embedder returned %d vectors, want 1", len(response.Vectors))
	}

	vector := response.Vectors[0]

	if len(vector) != e.cfg.Dim {
		return nil, fmt.Errorf("embedder model %q returned %d dimensions, want %d", response.Model, len(vector), e.cfg.Dim)
	}

	return vector, nil
}

func errorDetail(body io.Reader) string {
	raw, err := io.ReadAll(io.LimitReader(body, errorDetailMaxBytes))
	if err != nil {
		return ""
	}

	var payload struct {
		Detail string `json:"detail"`
	}

	if err := json.Unmarshal(raw, &payload); err == nil && payload.Detail != "" {
		return payload.Detail
	}

	return strings.TrimSpace(string(raw))
}
