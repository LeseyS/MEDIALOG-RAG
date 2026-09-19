package usecase

import (
	"context"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

type Postgres interface {
	SectionByKey(ctx context.Context, key string) (domain.Section, error)
	SectionsByKeys(ctx context.Context, keys []string) ([]domain.Section, error)
	ImagesBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Image, error)
	ImageByID(ctx context.Context, id int) (domain.Image, error)
	ChunksBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Chunk, error)
	SaveQuery(ctx context.Context, entry domain.QueryLog) (int, error)
	SaveFeedback(ctx context.Context, feedback domain.Feedback) error
	DeleteFeedback(ctx context.Context, queryID int) error
	Ping(ctx context.Context) error
	SearchSections(ctx context.Context, params domain.SearchParams) ([]domain.ScoredKey, error)
}

type Embedder interface {
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
	EmbedQueries(ctx context.Context, texts []string) ([][]float32, error)
	Health(ctx context.Context) (domain.EmbedderInfo, error)
}

type LLM interface {
	Complete(ctx context.Context, system, user string) (domain.Completion, error)
}

type UseCase struct {
	postgres Postgres
	embedder Embedder
	llm      LLM
}

func New(postgres Postgres, embedder Embedder, llm LLM) *UseCase {
	return &UseCase{
		postgres: postgres,
		embedder: embedder,
		llm:      llm,
	}
}
