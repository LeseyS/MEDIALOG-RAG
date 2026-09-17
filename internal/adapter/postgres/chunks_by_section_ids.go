package postgres

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) ChunksBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Chunk, error) {
	sql := `select id, section_id, ordinal, text
		from chunks
		where section_id = any($1::bigint[])
		order by section_id, ordinal`

	txOrPool := transaction.TryExtractTX(ctx)

	rows, err := txOrPool.Query(ctx, sql, sectionIDs)
	if err != nil {
		return nil, fmt.Errorf("query chunks by section ids: %w", err)
	}

	defer rows.Close()

	out := make(map[int][]domain.Chunk, len(sectionIDs))

	for rows.Next() {
		var chunk domain.Chunk

		if err := rows.Scan(&chunk.ID, &chunk.SectionID, &chunk.Ordinal, &chunk.Text); err != nil {
			return nil, fmt.Errorf("scan chunk: %w", err)
		}

		out[chunk.SectionID] = append(out[chunk.SectionID], chunk)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chunks: %w", err)
	}

	return out, nil
}
