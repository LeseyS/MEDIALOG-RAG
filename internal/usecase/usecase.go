package usecase

import (
	"context"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

type Postgres interface {
	Ping(ctx context.Context) error
	InTransaction(ctx context.Context, fn func(ctx context.Context) error) error

	SearchSections(ctx context.Context, params domain.SectionSearchParams) ([]domain.SectionHit, error)
	SectionsByKeys(ctx context.Context, keys []string) ([]domain.Section, error)
	ChunksBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Chunk, error)
	ImagesBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Image, error)
	ImageByID(ctx context.Context, id int) (domain.Image, error)

	SaveQuery(ctx context.Context, entry domain.QueryLog) (int, error)
	QueryOwned(ctx context.Context, queryID, userID int) (bool, error)
	SaveFeedback(ctx context.Context, feedback domain.Feedback) error
	DeleteFeedback(ctx context.Context, queryID, userID int) error

	CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error)
	UserByEmail(ctx context.Context, email string) (domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	SetUserPassword(ctx context.Context, email, passwordHash string) (int, error)
	SetUserDisabled(ctx context.Context, email string, disabled bool) (int, error)
	CreateSession(ctx context.Context, session domain.Session) error
	UserBySession(ctx context.Context, tokenHash string) (domain.User, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteUserSessions(ctx context.Context, userID int) error

	SearchPlanfixTasks(ctx context.Context, params domain.TaskSearchParams) ([]domain.TaskHit, error)
	PlanfixChunkHashes(ctx context.Context, taskIDs []int, model string) (map[int]string, error)
	SavePlanfixTask(ctx context.Context, task domain.PlanfixTask) error
	SavePlanfixChunk(ctx context.Context, chunk domain.PlanfixChunk) error
}

type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	Health(ctx context.Context) (domain.EmbedderInfo, error)
}

type LLM interface {
	Complete(ctx context.Context, system, user string) (domain.Completion, error)
}

type Passwords interface {
	Hash(plain string) (string, error)
	Compare(hash, plain string) error
	CompareAbsent(plain string)
}

type UseCase struct {
	postgres  Postgres
	embedder  Embedder
	llm       LLM
	passwords Passwords
}

func New(postgres Postgres, embedder Embedder, llm LLM, passwords Passwords) *UseCase {
	return &UseCase{
		postgres:  postgres,
		embedder:  embedder,
		llm:       llm,
		passwords: passwords,
	}
}
