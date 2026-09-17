package postgres

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) SaveQuery(ctx context.Context, entry domain.QueryLog) error {
	sql := `insert into queries
		(kind, query, sections, top_section_key, top_score, degraded, reason,
		 model, prompt_tokens, completion_tokens, took_ms)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	txOrPool := transaction.TryExtractTX(ctx)

	_, err := txOrPool.Exec(ctx, sql,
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
	)
	if err != nil {
		return fmt.Errorf("save query: %w", err)
	}

	return nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}

	return value
}
