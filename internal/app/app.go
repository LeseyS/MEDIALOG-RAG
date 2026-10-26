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

func Run(ctx context.Context) error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("config.New: %w", err)
	}

	stopLogger, err := logger.Init(ctx, cfg.Logger)
	if err != nil {
		return fmt.Errorf("logger.Init: %w", err)
	}

	defer stopLogger()

	pgPool, err := pgpool.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("postgres.New: %w", err)
	}

	defer pgPool.Close()

	transaction.Init(pgPool)

	uc := usecase.New(
		postgres.New(),
		embedder.New(cfg.Embedder),
		openrouter.New(cfg.LLM),
		password.New(cfg.Auth.BcryptCost),
	)

	if query := strings.Join(os.Args[1:], " "); query != "" {
		return search(ctx, uc, query, dto.SearchSettingsIn{
			CandidateLimit: cfg.Search.CandidateLimit,
			TopK:           cfg.Search.TopK,
			RRFConstant:    cfg.Search.RRFConstant,
		})
	}

	mux := router.New()
	mux.Handle("/metrics", promhttp.Handler())
	controller.Router(mux, uc, cfg, metrics.NewHTTPServer())

	server, err := httpserver.New(ctx, mux, cfg.HTTPServer)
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

func search(ctx context.Context, uc *usecase.UseCase, query string, settings dto.SearchSettingsIn) error {
	found, err := uc.SearchSections(ctx, query, settings)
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
