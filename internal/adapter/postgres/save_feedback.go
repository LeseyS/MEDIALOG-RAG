package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const foreignKeyViolation = "23503"

func (p *Postgres) SaveFeedback(ctx context.Context, feedback domain.Feedback) error {
	sql := `insert into feedback (query_id, user_id, helpful, comment)
		values ($1, $2, $3, $4)
		on conflict (query_id) do update
		set user_id = excluded.user_id,
		    helpful = excluded.helpful,
		    comment = excluded.comment,
		    created_at = now()`

	txOrPool := transaction.TryExtractTX(ctx)

	_, err := txOrPool.Exec(ctx, sql, feedback.QueryID, nullableID(feedback.UserID), feedback.Helpful, nullable(feedback.Comment))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
			return fmt.Errorf("query %d: %w", feedback.QueryID, domain.ErrNotFound)
		}

		return fmt.Errorf("save feedback: %w", err)
	}

	return nil
}

func (p *Postgres) DeleteFeedback(ctx context.Context, queryID int) error {
	txOrPool := transaction.TryExtractTX(ctx)

	if _, err := txOrPool.Exec(ctx, `delete from feedback where query_id = $1`, queryID); err != nil {
		return fmt.Errorf("delete feedback: %w", err)
	}

	return nil
}

func nullableID(id int) any {
	if id == 0 {
		return nil
	}

	return id
}
