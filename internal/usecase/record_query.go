package usecase

import (
	"context"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) RecordQuery(ctx context.Context, entry dto.QueryLogIn) {
	if err := uc.postgres.SaveQuery(ctx, domain.QueryLog(entry)); err != nil {
		log.Warn().Err(err).Msg("usecase: query not stored")
	}
}
