package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/LeseyS/MEDIALOG-RAG/internal/app"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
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

	a, err := app.New(ctx)
	if err != nil {
		return fmt.Errorf("app.New: %w", err)
	}

	defer a.Close()

	out, err := a.UseCase.LoadPlanfixTasks(ctx, tasks, dto.PlanfixLoadSettingsIn{BatchSize: *batchSize})
	if err != nil {
		return fmt.Errorf("usecase.LoadPlanfixTasks: %w", err)
	}

	for _, warning := range out.Warnings {
		fmt.Printf("task %d: %s\n", warning.TaskID, warning.Problem)
	}

	fmt.Printf("%d tasks saved, %d embedded with %s, %d unchanged\n", out.Tasks, out.Embedded, out.Model, out.Unchanged)

	return nil
}
