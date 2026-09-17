package v1

import (
	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

type Handlers struct {
	useCase *usecase.UseCase
	search  config.Search
	help    config.Help
	llm     config.LLM
}

func New(uc *usecase.UseCase, search config.Search, help config.Help, llm config.LLM) *Handlers {
	return &Handlers{
		useCase: uc,
		search:  search,
		help:    help,
		llm:     llm,
	}
}
