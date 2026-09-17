package postgres

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) ImagesBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Image, error) {
	result := make(map[int][]domain.Image, len(sectionIDs))

	if len(sectionIDs) == 0 {
		return result, nil
	}

	const query = `
		SELECT section_id, id, image_key, stored_path, caption, ordinal
		FROM images
		WHERE section_id = ANY($1::int[])
		ORDER BY section_id, ordinal`

	txOrPool := transaction.TryExtractTX(ctx)

	rows, err := txOrPool.Query(ctx, query, sectionIDs)
	if err != nil {
		return nil, fmt.Errorf("ImagesBySectionIDs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			sectionID int
			img       domain.Image
		)

		if err := rows.Scan(
			&sectionID,
			&img.ID,
			&img.ImageKey,
			&img.StoredPath,
			&img.Caption,
			&img.Ordinal,
		); err != nil {
			return nil, fmt.Errorf("ImagesBySectionIDs: scan: %w", err)
		}

		result[sectionID] = append(result[sectionID], img)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ImagesBySectionIDs: rows: %w", err)
	}

	return result, nil
}
