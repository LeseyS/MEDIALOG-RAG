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
	Ping(ctx context.Context) error
	SearchSections(ctx context.Context, params domain.SearchParams) ([]domain.ScoredKey, error)
}

type Embedder interface {
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
	Health(ctx context.Context) (domain.EmbedderInfo, error)
}

type UseCase struct {
	postgres Postgres
	embedder Embedder
}

func New(postgres Postgres, embedder Embedder) *UseCase {
	return &UseCase{
		postgres: postgres,
		embedder: embedder,
	}
}
