package usecase

import (
	"context"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) Health(ctx context.Context) dto.HealthOut {
	var out dto.HealthOut

	if err := uc.postgres.Ping(ctx); err != nil {
		out.PostgresError = err.Error()
	} else {
		out.Postgres = true
	}

	info, err := uc.embedder.Health(ctx)
	if err != nil {
		out.EmbedderError = err.Error()
	} else {
		out.Embedder = true
	}

	out.Model = info.Model
	out.Device = info.Device
	out.Dimension = info.Dimension

	return out
}
