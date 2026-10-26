package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/embedder"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/openrouter"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/password"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/postgres"
	controller "github.com/LeseyS/MEDIALOG-RAG/internal/controller/http"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/httpserver"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/logger"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/metrics"
	pgpool "github.com/LeseyS/MEDIALOG-RAG/pkg/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/router"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

type App struct {
	Config  config.Config
	UseCase *usecase.UseCase
	close   func()
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.New()
	if err != nil {
		return nil, fmt.Errorf("config.New: %w", err)
	}

	stopLogger, err := logger.Init(ctx, cfg.Logger)
	if err != nil {
		return nil, fmt.Errorf("logger.Init: %w", err)
	}

	pool, err := pgpool.New(ctx, cfg.Postgres)
	if err != nil {
		stopLogger()

		return nil, fmt.Errorf("postgres.New: %w", err)
	}

	transaction.Init(pool)

	uc := usecase.New(
		postgres.New(),
		embedder.New(cfg.Embedder),
		openrouter.New(cfg.LLM),
		password.New(cfg.Auth.BcryptCost),
	)

	return &App{
		Config:  cfg,
		UseCase: uc,
		close: func() {
			pool.Close()
			stopLogger()
		},
	}, nil
}

func (a *App) Close() {
	a.close()
}

func Run(ctx context.Context) error {
	a, err := New(ctx)
	if err != nil {
		return err
	}

	defer a.Close()

	if query := strings.Join(os.Args[1:], " "); query != "" {
		return a.printSearch(ctx, query)
	}

	return a.serve(ctx)
}

func (a *App) serve(ctx context.Context) error {
	mux := router.New()
	mux.Handle("/metrics", promhttp.Handler())
	controller.Router(mux, a.UseCase, a.Config, metrics.NewHTTPServer())

	server, err := httpserver.New(ctx, mux, a.Config.HTTPServer)
	if err != nil {
		return fmt.Errorf("httpserver.New: %w", err)
	}

	log.Info().Msg("app: started")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sig:
		log.Info().Msg("app: got signal to stop")
	case err := <-server.Notify():
		if err != nil {
			return fmt.Errorf("http server: %w", err)
		}
	}

	server.Close() //nolint:contextcheck

	return nil
}

func (a *App) printSearch(ctx context.Context, query string) error {
	search := a.Config.Search

	found, err := a.UseCase.SearchSections(ctx, query, dto.SearchSettingsIn{
		CandidateLimit: search.CandidateLimit,
		TopK:           search.TopK,
		RRFConstant:    search.RRFConstant,
		MaxQueryChars:  search.MaxQueryChars,
	})
	if err != nil {
		return fmt.Errorf("usecase.SearchSections: %w", err)
	}

	for i, section := range found {
		fmt.Printf("%d. %.5f  %s\n   %s\n   %s\n\n",
			i+1,
			section.Score,
			section.Title,
			strings.Join(section.Breadcrumbs, " → "),
			section.ChmLink,
		)
	}

	return nil
}
