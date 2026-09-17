package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) SectionByKey(ctx context.Context, key string) (domain.Section, error) {
	sqlSec := `SELECT id, section_key, title, breadcrumbs, markdown, source_path, chm_link, version
		FROM sections
		WHERE section_key = $1`

	var section domain.Section

	dest := []any{
		&section.ID,
		&section.Key,
		&section.Title,
		&section.Breadcrumbs,
		&section.Markdown,
		&section.SourcePath,
		&section.ChmLink,
		&section.Version,
	}

	txOrPool := transaction.TryExtractTX(ctx)

	err := txOrPool.QueryRow(ctx, sqlSec, key).Scan(dest...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Section{}, fmt.Errorf("section %q: %w", key, domain.ErrNotFound)
		}

		return domain.Section{}, fmt.Errorf("query section by key: %w", err)
	}

	return section, nil
}
