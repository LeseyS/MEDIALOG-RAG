package postgres

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) SectionsByKeys(ctx context.Context, keys []string) ([]domain.Section, error) {
	sql := `SELECT id, section_key, title, breadcrumbs, markdown, source_path, chm_link, version
		FROM sections
		WHERE section_key = ANY($1::text[])`

	txOrPool := transaction.TryExtractTX(ctx)

	rows, err := txOrPool.Query(ctx, sql, keys)
	if err != nil {
		return nil, fmt.Errorf("query sections by keys: %w", err)
	}

	defer rows.Close()

	var sections []domain.Section
	for rows.Next() {
		var res domain.Section

		dest := []any{
			&res.ID,
			&res.Key,
			&res.Title,
			&res.Breadcrumbs,
			&res.Markdown,
			&res.SourcePath,
			&res.ChmLink,
			&res.Version,
		}

		if err := rows.Scan(dest...); err != nil {
			return nil, fmt.Errorf("scan section: %w", err)
		}

		sections = append(sections, domain.Section{
			ID:          res.ID,
			Title:       res.Title,
			Key:         res.Key,
			Breadcrumbs: res.Breadcrumbs,
			Markdown:    res.Markdown,
			SourcePath:  res.SourcePath,
			ChmLink:     res.ChmLink,
			Version:     res.Version,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sections: %w", err)
	}

	return sections, nil
}
