package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/embedder"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/openrouter"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/password"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
	pgpool "github.com/LeseyS/MEDIALOG-RAG/pkg/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	path := flag.String("file", "", "jsonl with planfix task summaries")
	batchSize := flag.Int("batch", 8, "texts per embedder request")
	flag.Parse()

	if *path == "" {
		return errors.New("usage: go run ./planfix -file summaries.jsonl")
	}

	tasks, err := readTasks(*path)
	if err != nil {
		return err
	}

	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("config.New: %w", err)
	}

	pool, err := pgpool.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("postgres.New: %w", err)
	}

	defer pool.Close()

	transaction.Init(pool)

	useCase := usecase.New(postgres.New(), embedder.New(cfg.Embedder), openrouter.New(cfg.LLM), password.New(cfg.Auth.BcryptCost))

	out, err := useCase.LoadPlanfixTasks(ctx, tasks, dto.PlanfixLoadSettingsIn{BatchSize: *batchSize})
	if err != nil {
		return fmt.Errorf("usecase.LoadPlanfixTasks: %w", err)
	}

	for _, warning := range out.Warnings {
		fmt.Printf("task %d: %s\n", warning.TaskID, warning.Problem)
	}

	fmt.Printf("%d tasks saved, %d embedded with %s, %d unchanged\n", out.Tasks, out.Embedded, out.Model, out.Unchanged)

	return nil
}
