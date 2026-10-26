package usecase

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) ImageByID(ctx context.Context, id int) (dto.ImageOut, error) {
	image, err := uc.postgres.ImageByID(ctx, id)
	if err != nil {
		return dto.ImageOut{}, fmt.Errorf("postgres.ImageByID: %w", err)
	}

	return dto.ImageOut{
		ID:       image.ID,
		ImageKey: image.ImageKey,
		Caption:  image.Caption,
	}, nil
}
