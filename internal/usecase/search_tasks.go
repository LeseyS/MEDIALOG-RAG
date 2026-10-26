package usecase

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) SearchTasks(ctx context.Context, query string, settings dto.TaskSearchSettingsIn) (dto.TaskSearchOut, error) {
	query, err := checkQuery(query, settings.MaxQueryChars)
	if err != nil {
		return dto.TaskSearchOut{}, err
	}

	if settings.TopK <= 0 || settings.MinScore < -1 || settings.MinScore > 1 {
		return dto.TaskSearchOut{}, domain.ErrInvalidSearchSettings
	}

	vectors, err := uc.embedder.Embed(ctx, []string{query})
	if err != nil {
		log.Warn().Err(err).Msg("usecase: embedder unavailable, tasks cannot be searched")

		return dto.TaskSearchOut{Degraded: true, Reason: domain.ErrEmbedderUnavailable.Error()}, nil
	}

	hits, err := uc.postgres.SearchPlanfixTasks(ctx, domain.TaskSearchParams{
		Vector:   vectors[0],
		Limit:    settings.TopK,
		MinScore: settings.MinScore,
	})
	if err != nil {
		return dto.TaskSearchOut{}, fmt.Errorf("postgres.SearchPlanfixTasks: %w", err)
	}

	out := dto.TaskSearchOut{Tasks: make([]dto.TaskHitOut, 0, len(hits))}

	for _, hit := range hits {
		out.Tasks = append(out.Tasks, dto.TaskHitOut{
			TaskID:         hit.Task.TaskID,
			URL:            hit.Task.URL,
			Title:          hit.Task.Title,
			Summary:        hit.Task.Summary,
			Keywords:       hit.Task.Keywords,
			Status:         hit.Task.Status,
			CreatedAt:      hit.Task.CreatedAt,
			LastActivityAt: hit.Task.LastActivityAt,
			Score:          hit.Score,
		})
	}

	return out, nil
}
