//go:build integration

package test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/password"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
	pgpool "github.com/LeseyS/MEDIALOG-RAG/pkg/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

var ctx = context.Background()

func Test_Integration(t *testing.T) {
	suite.Run(t, &Suite{})
}

type Suite struct {
	suite.Suite
	*require.Assertions

	pool    *pgpool.Pool
	repo    *postgres.Postgres
	useCase *usecase.UseCase
}

func (s *Suite) SetupSuite() {
	pool, err := pgpool.New(ctx, pgpool.Config{
		User:     env("POSTGRES_USER", "medialog_rt"),
		Password: env("POSTGRES_PASSWORD", "rt"),
		Host:     env("POSTGRES_HOST", "localhost"),
		Port:     env("POSTGRES_PORT", "5432"),
		DBName:   env("POSTGRES_DB_NAME", "medialog"),
	})
	if err != nil {
		s.T().Skipf("postgres is not reachable: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		s.T().Skipf("postgres is not reachable: %v", err)
	}

	transaction.Init(pool)

	s.pool = pool
	s.repo = postgres.New()
	s.useCase = usecase.New(s.repo, offlineEmbedder{}, offlineLLM{}, password.New(4))
}

func (s *Suite) TearDownSuite() {
	if s.pool != nil {
		s.pool.Close()
	}
}

func (s *Suite) SetupTest() {
	s.Assertions = require.New(s.T())
}

type offlineEmbedder struct{}

func (offlineEmbedder) EmbedQuery(context.Context, string) ([]float32, error) {
	return nil, domain.ErrEmbedderUnavailable
}

func (offlineEmbedder) EmbedQueries(context.Context, []string) ([][]float32, error) {
	return nil, domain.ErrEmbedderUnavailable
}

func (offlineEmbedder) Health(context.Context) (domain.EmbedderInfo, error) {
	return domain.EmbedderInfo{}, domain.ErrEmbedderUnavailable
}

type offlineLLM struct{}

func (offlineLLM) Complete(context.Context, string, string) (domain.Completion, error) {
	return domain.Completion{}, domain.ErrLLMUnavailable
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}
