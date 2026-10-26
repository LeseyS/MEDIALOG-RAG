package v1

import (
	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

type Handlers struct {
	useCase       *usecase.UseCase
	search        config.Search
	help          config.Help
	llm           config.LLM
	auth          config.Auth
	loginsByEmail *limiter
	loginsByIP    *limiter
}

func New(uc *usecase.UseCase, cfg config.Config) *Handlers {
	return &Handlers{
		useCase:       uc,
		search:        cfg.Search,
		help:          cfg.Help,
		llm:           cfg.LLM,
		auth:          cfg.Auth,
		loginsByEmail: newLimiter(cfg.Auth.MaxLoginAttempts, cfg.Auth.LoginWindow),
		loginsByIP:    newLimiter(cfg.Auth.MaxLoginAttemptsPerIP, cfg.Auth.LoginWindow),
	}
}
