package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func (e *Embedder) EmbedQueries(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	endpoint, err := url.JoinPath(e.cfg.URL, embedPath)
	if err != nil {
		return nil, fmt.Errorf("build embedder url: %w", err)
	}

	body, err := json.Marshal(embedRequest{Texts: texts})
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

	if len(response.Vectors) != len(texts) {
		return nil, fmt.Errorf("embedder returned %d vectors, want %d", len(response.Vectors), len(texts))
	}

	for i, vector := range response.Vectors {
		if len(vector) != e.cfg.Dim {
			return nil, fmt.Errorf("embedder model %q returned %d dimensions for text %d, want %d",
				response.Model, len(vector), i, e.cfg.Dim)
		}
	}

	return response.Vectors, nil
}
