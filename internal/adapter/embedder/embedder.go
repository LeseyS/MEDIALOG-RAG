package embedder

import (
	"net/http"

	"github.com/LeseyS/MEDIALOG-RAG/config"
)

type Embedder struct {
	client *http.Client
	cfg    config.Embedder
}

func New(cfg config.Embedder) *Embedder {
	return &Embedder{
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
		cfg: cfg,
	}
}
