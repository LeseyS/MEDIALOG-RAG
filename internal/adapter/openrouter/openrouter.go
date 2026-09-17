package openrouter

import (
	"net/http"

	"github.com/LeseyS/MEDIALOG-RAG/config"
)

type OpenRouter struct {
	client *http.Client
	cfg    config.LLM
}

func New(cfg config.LLM) *OpenRouter {
	return &OpenRouter{
		client: &http.Client{Timeout: cfg.Timeout},
		cfg:    cfg,
	}
}
