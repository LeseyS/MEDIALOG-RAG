package domain

import "errors"

var (
	ErrNotFound              = errors.New("not found")
	ErrEmbedderUnavailable   = errors.New("embedder unavailable")
	ErrEmptyQuery            = errors.New("empty query")
	ErrInvalidSearchSettings = errors.New("invalid search settings")
	ErrLLMUnavailable        = errors.New("llm unavailable")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrEmailTaken            = errors.New("email already registered")
	ErrPasswordTooShort      = errors.New("password too short")
	ErrPasswordTooLong       = errors.New("password too long")
	ErrInvalidEmail          = errors.New("invalid email")
	ErrQueryTooLong          = errors.New("query too long")
	ErrTooManyAttempts       = errors.New("too many attempts")
	ErrInvalidPlanfixTask    = errors.New("invalid planfix task")
	ErrDuplicatePlanfixTask  = errors.New("planfix task appears twice")
	ErrInvalidLoadSettings   = errors.New("invalid load settings")
)
