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

	var id int

	err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql,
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

func (p *Postgres) QueryOwned(ctx context.Context, queryID, userID int) (bool, error) {
	sql := `select exists (select 1 from queries where id = $1 and user_id = $2)`

	var owned bool

	if err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, queryID, userID).Scan(&owned); err != nil {
		return false, fmt.Errorf("query ownership: %w", err)
	}

	return owned, nil
}

func (p *Postgres) SaveFeedback(ctx context.Context, feedback domain.Feedback) error {
	sql := `insert into feedback (query_id, user_id, helpful, comment)
		select q.id, q.user_id, $3, $4
		from queries q
		where q.id = $1 and q.user_id = $2
		on conflict (query_id) do update
		set helpful = excluded.helpful,
		    comment = excluded.comment,
		    created_at = now()`

	tag, err := transaction.TryExtractTX(ctx).Exec(ctx, sql, feedback.QueryID, feedback.UserID, feedback.Helpful, nullable(feedback.Comment))
	if err != nil {
		return fmt.Errorf("save feedback: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("query %d: %w", feedback.QueryID, domain.ErrNotFound)
	}

	return nil
}

func (p *Postgres) DeleteFeedback(ctx context.Context, queryID, userID int) error {
	sql := `delete from feedback f
		using queries q
		where f.query_id = $1 and q.id = f.query_id and q.user_id = $2`

	if _, err := transaction.TryExtractTX(ctx).Exec(ctx, sql, queryID, userID); err != nil {
		return fmt.Errorf("delete feedback: %w", err)
	}

	return nil
}
