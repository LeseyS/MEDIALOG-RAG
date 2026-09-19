package usecase

import (
	"context"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) RecordQuery(ctx context.Context, entry dto.QueryLogIn) int {
	id, err := uc.postgres.SaveQuery(ctx, domain.QueryLog(entry))
	if err != nil {
		log.Warn().Err(err).Msg("usecase: query not stored")

		return 0
	}

	return id
}
