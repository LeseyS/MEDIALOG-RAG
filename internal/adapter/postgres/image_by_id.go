package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) ImageByID(ctx context.Context, id int) (domain.Image, error) {
	sql := `select id, image_key, stored_path, caption, ordinal
		from images
		where id = $1`

	var image domain.Image

	dest := []any{
		&image.ID,
		&image.ImageKey,
		&image.StoredPath,
		&image.Caption,
		&image.Ordinal,
	}

	txOrPool := transaction.TryExtractTX(ctx)

	if err := txOrPool.QueryRow(ctx, sql, id).Scan(dest...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Image{}, fmt.Errorf("image %d: %w", id, domain.ErrNotFound)
		}

		return domain.Image{}, fmt.Errorf("query image by id: %w", err)
	}

	return image, nil
}
