package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) SearchTasks(ctx context.Context, query string, settings dto.TaskSearchSettingsIn) (dto.TaskSearchOut, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return dto.TaskSearchOut{}, domain.ErrEmptyQuery
	}

	if settings.TopK <= 0 || settings.MinScore < -1 || settings.MinScore > 1 {
		return dto.TaskSearchOut{}, domain.ErrInvalidSearchSettings
	}

	vector, err := uc.embedder.EmbedQuery(ctx, query)
	if err != nil {
		log.Warn().Err(err).Msg("usecase: embedder unavailable, tasks cannot be searched")

		return dto.TaskSearchOut{Degraded: true, Reason: domain.ErrEmbedderUnavailable.Error()}, nil
	}

	found, err := uc.postgres.SearchPlanfixTasks(ctx, domain.PlanfixSearchParams{
		Vector:   vector,
		Limit:    settings.TopK,
		MinScore: settings.MinScore,
	})
	if err != nil {
		return dto.TaskSearchOut{}, fmt.Errorf("postgres.SearchPlanfixTasks: %w", err)
	}

	out := dto.TaskSearchOut{Tasks: make([]dto.TaskHitOut, 0, len(found))}

	for _, hit := range found {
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
