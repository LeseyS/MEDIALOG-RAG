package embedder

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

const healthPath = "health"

type healthResponse struct {
	Status    string `json:"status"`
	Model     string `json:"model"`
	Device    string `json:"device"`
	Dimension int    `json:"dimension"`
}

func (e *Embedder) Health(ctx context.Context) (domain.EmbedderInfo, error) {
	endpoint, err := url.JoinPath(e.cfg.URL, healthPath)
	if err != nil {
		return domain.EmbedderInfo{}, fmt.Errorf("build embedder url: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return domain.EmbedderInfo{}, fmt.Errorf("create health request: %w", err)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return domain.EmbedderInfo{}, fmt.Errorf("call embedder: %w", err)
	}

	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		detail := errorDetail(resp.Body)
		if detail == "" {
			return domain.EmbedderInfo{}, fmt.Errorf("embedder status %d", resp.StatusCode)
		}

		return domain.EmbedderInfo{}, fmt.Errorf("embedder status %d: %s", resp.StatusCode, detail)
	}

	var response healthResponse

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return domain.EmbedderInfo{}, fmt.Errorf("decode health response: %w", err)
	}

	info := domain.EmbedderInfo{
		Model:     response.Model,
		Device:    response.Device,
		Dimension: response.Dimension,
	}

	if response.Dimension != e.cfg.Dim {
		return info, fmt.Errorf("embedder model %q reports %d dimensions, want %d", response.Model, response.Dimension, e.cfg.Dim)
	}

	return info, nil
}
