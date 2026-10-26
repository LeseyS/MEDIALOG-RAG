package postgres

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) SaveQuery(ctx context.Context, entry domain.QueryLog) (int, error) {
	sql := `insert into queries
		(kind, query, sections, top_section_key, top_score, degraded, reason,
		 model, prompt_tokens, completion_tokens, took_ms, answer, user_id)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		returning id`

	txOrPool := transaction.TryExtractTX(ctx)

	var id int

	err := txOrPool.QueryRow(ctx, sql,
		entry.Kind,
		entry.Query,
		entry.Sections,
		nullable(entry.TopSectionKey),
		entry.TopScore,
		entry.Degraded,
		nullable(entry.Reason),
		nullable(entry.Model),
		entry.PromptTokens,
		entry.CompletionTokens,
		entry.TookMS,
		nullable(entry.Answer),
		nullableID(entry.UserID),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("save query: %w", err)
	}

	return id, nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func nullableID(id int) any {
	if id == 0 {
		return nil
	}

	return id
}
