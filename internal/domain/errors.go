package domain

import "errors"

var (
	ErrNotFound              = errors.New("not found")
	ErrEmbedderUnavailable   = errors.New("embedder unavailable")
	ErrEmptyQuery            = errors.New("empty query")
	ErrInvalidSearchSettings = errors.New("invalid search settings")
	ErrLLMUnavailable        = errors.New("llm unavailable")
)
