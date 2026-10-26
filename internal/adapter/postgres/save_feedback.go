package postgres

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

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

func (p *Postgres) QueryOwned(ctx context.Context, queryID, userID int) (bool, error) {
	sql := `select exists (select 1 from queries where id = $1 and user_id = $2)`

	var owned bool

	if err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, queryID, userID).Scan(&owned); err != nil {
		return false, fmt.Errorf("query ownership: %w", err)
	}

	return owned, nil
}
