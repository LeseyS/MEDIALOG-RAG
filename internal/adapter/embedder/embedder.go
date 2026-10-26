package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

const errorDetailMaxBytes = 4096

type Embedder struct {
	client *http.Client
	cfg    config.Embedder
}

type embedRequest struct {
	Texts []string `json:"texts"`
}

type embedResponse struct {
	Model   string      `json:"model"`
	Vectors [][]float32 `json:"vectors"`
}

type healthResponse struct {
	Model     string `json:"model"`
	Device    string `json:"device"`
	Dimension int    `json:"dimension"`
}

func New(cfg config.Embedder) *Embedder {
	return &Embedder{
		client: &http.Client{Timeout: cfg.Timeout},
		cfg:    cfg,
	}
}

func (e *Embedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	var response embedResponse

	if err := e.call(ctx, http.MethodPost, "embed", embedRequest{Texts: texts}, &response); err != nil {
		return nil, err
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

func (e *Embedder) Health(ctx context.Context) (domain.EmbedderInfo, error) {
	var response healthResponse

	if err := e.call(ctx, http.MethodGet, "health", nil, &response); err != nil {
		return domain.EmbedderInfo{}, err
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

func (e *Embedder) call(ctx context.Context, method, path string, request, response any) error {
	endpoint, err := url.JoinPath(e.cfg.URL, path)
	if err != nil {
		return fmt.Errorf("build embedder url: %w", err)
	}

	var body io.Reader

	if request != nil {
		raw, err := json.Marshal(request)
		if err != nil {
			return fmt.Errorf("marshal embedder request: %w", err)
		}

		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return fmt.Errorf("create embedder request: %w", err)
	}

	if request != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("call embedder: %w", err)
	}

	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		if detail := errorDetail(resp.Body); detail != "" {
			return fmt.Errorf("embedder status %d: %s", resp.StatusCode, detail)
		}

		return fmt.Errorf("embedder status %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(response); err != nil {
		return fmt.Errorf("decode embedder response: %w", err)
	}

	return nil
}

func errorDetail(body io.Reader) string {
	raw, err := io.ReadAll(io.LimitReader(body, errorDetailMaxBytes))
	if err != nil {
		return ""
	}

	var payload struct {
		Detail string `json:"detail"`
	}

	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}

	return payload.Detail
}
