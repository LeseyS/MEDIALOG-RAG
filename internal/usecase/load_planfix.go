package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) LoadPlanfixTasks(ctx context.Context, tasks []domain.PlanfixTask, settings dto.PlanfixLoadSettingsIn) (dto.PlanfixLoadOut, error) {
	if settings.BatchSize <= 0 {
		return dto.PlanfixLoadOut{}, domain.ErrInvalidLoadSettings
	}

	ids, warnings, err := checkPlanfixTasks(tasks)
	if err != nil {
		return dto.PlanfixLoadOut{}, err
	}

	info, err := uc.embedder.Health(ctx)
	if err != nil {
		return dto.PlanfixLoadOut{}, fmt.Errorf("embedder.Health: %w", err)
	}

	if info.Model == "" {
		return dto.PlanfixLoadOut{}, fmt.Errorf("embedder reported no model name: %w", domain.ErrEmbedderUnavailable)
	}

	stored, err := uc.postgres.PlanfixChunkHashes(ctx, ids, info.Model)
	if err != nil {
		return dto.PlanfixLoadOut{}, fmt.Errorf("postgres.PlanfixChunkHashes: %w", err)
	}

	chunks := changedPlanfixChunks(tasks, stored, info.Model)

	if err := uc.embedPlanfixChunks(ctx, chunks, settings.BatchSize); err != nil {
		return dto.PlanfixLoadOut{}, err
	}

	err = uc.postgres.InTransaction(ctx, func(ctx context.Context) error {
		for _, task := range tasks {
			if err := uc.postgres.SavePlanfixTask(ctx, task); err != nil {
				return fmt.Errorf("postgres.SavePlanfixTask: %w", err)
			}
		}

		for _, chunk := range chunks {
			if err := uc.postgres.SavePlanfixChunk(ctx, chunk); err != nil {
				return fmt.Errorf("postgres.SavePlanfixChunk: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return dto.PlanfixLoadOut{}, fmt.Errorf("postgres.InTransaction: %w", err)
	}

	return dto.PlanfixLoadOut{
		Tasks:     len(tasks),
		Embedded:  len(chunks),
		Unchanged: len(tasks) - len(chunks),
		Model:     info.Model,
		Warnings:  warnings,
	}, nil
}

func checkPlanfixTasks(tasks []domain.PlanfixTask) ([]int, []dto.PlanfixWarning, error) {
	ids := make([]int, 0, len(tasks))
	seen := make(map[int]bool, len(tasks))

	var warnings []dto.PlanfixWarning

	for _, task := range tasks {
		if err := task.Validate(); err != nil {
			return nil, nil, fmt.Errorf("task.Validate: %w", err)
		}

		if seen[task.TaskID] {
			return nil, nil, fmt.Errorf("task %d: %w", task.TaskID, domain.ErrDuplicatePlanfixTask)
		}

		seen[task.TaskID] = true
		ids = append(ids, task.TaskID)

		for _, problem := range task.Problems() {
			warnings = append(warnings, dto.PlanfixWarning{TaskID: task.TaskID, Problem: problem})
		}
	}

	return ids, warnings, nil
}

func changedPlanfixChunks(tasks []domain.PlanfixTask, stored map[int]string, model string) []domain.PlanfixChunk {
	var chunks []domain.PlanfixChunk

	for _, task := range tasks {
		hash := textHash(task.EmbedText)
		if stored[task.TaskID] == hash {
			continue
		}

		chunks = append(chunks, domain.PlanfixChunk{
			TaskID:   task.TaskID,
			Ordinal:  domain.PlanfixSummaryOrdinal,
			Text:     task.EmbedText,
			TextHash: hash,
			Model:    model,
		})
	}

	return chunks
}

func (uc *UseCase) embedPlanfixChunks(ctx context.Context, chunks []domain.PlanfixChunk, batchSize int) error {
	for start := 0; start < len(chunks); start += batchSize {
		batch := chunks[start:min(start+batchSize, len(chunks))]

		texts := make([]string, 0, len(batch))
		for _, chunk := range batch {
			texts = append(texts, chunk.Text)
		}

		vectors, err := uc.embedder.EmbedQueries(ctx, texts)
		if err != nil {
			return fmt.Errorf("embed planfix tasks %d-%d: %w", batch[0].TaskID, batch[len(batch)-1].TaskID, err)
		}

		if len(vectors) != len(batch) {
			return fmt.Errorf("embedder returned %d vectors for %d planfix tasks", len(vectors), len(batch))
		}

		for i := range batch {
			batch[i].Embedding = vectors[i]
		}
	}

	return nil
}

func textHash(text string) string {
	sum := sha256.Sum256([]byte(text))

	return hex.EncodeToString(sum[:])
}
