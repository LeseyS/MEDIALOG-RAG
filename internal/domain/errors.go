package domain

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrEmbedderUnavailable = errors.New("embedder unavailable")
)
