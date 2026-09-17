package v1

import (
	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

type Handlers struct {
	useCase *usecase.UseCase
	search  config.Search
	help    config.Help
}

func New(uc *usecase.UseCase, search config.Search, help config.Help) *Handlers {
	return &Handlers{
		useCase: uc,
		search:  search,
		help:    help,
	}
}
