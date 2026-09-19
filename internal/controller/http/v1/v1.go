package v1

import (
	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

type Handlers struct {
	useCase  *usecase.UseCase
	search   config.Search
	help     config.Help
	llm      config.LLM
	auth     config.Auth
	attempts *attempts
}

func New(uc *usecase.UseCase, cfg config.Config) *Handlers {
	return &Handlers{
		useCase:  uc,
		search:   cfg.Search,
		help:     cfg.Help,
		llm:      cfg.LLM,
		auth:     cfg.Auth,
		attempts: newAttempts(cfg.Auth.MaxLoginAttempts, cfg.Auth.LoginWindow),
	}
}
