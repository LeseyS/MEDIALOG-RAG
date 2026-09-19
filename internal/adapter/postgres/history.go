package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const historyColumns = `id, query, coalesce(answer, ''), degraded, coalesce(reason, ''), created_at`

func (p *Postgres) HistoryByUser(ctx context.Context, userID, limit int) ([]domain.HistoryEntry, error) {
	sql := `select ` + historyColumns + `
		from queries
		where user_id = $1 and kind = $2
		order by id desc
		limit $3`

	rows, err := transaction.TryExtractTX(ctx).Query(ctx, sql, userID, domain.QueryKindAnswer, limit)
	if err != nil {
		return nil, fmt.Errorf("query history: %w", err)
	}

	defer rows.Close()

	var entries []domain.HistoryEntry

	for rows.Next() {
		var entry domain.HistoryEntry

		if err := rows.Scan(&entry.QueryID, &entry.Query, &entry.Answer, &entry.Degraded, &entry.Reason, &entry.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan history entry: %w", err)
		}

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate history: %w", err)
	}

	return entries, nil
}

func (p *Postgres) HistoryEntry(ctx context.Context, queryID, userID int) (domain.HistoryEntry, error) {
	sql := `select ` + historyColumns + ` from queries where id = $1 and user_id = $2`

	var entry domain.HistoryEntry

	err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, queryID, userID).
		Scan(&entry.QueryID, &entry.Query, &entry.Answer, &entry.Degraded, &entry.Reason, &entry.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.HistoryEntry{}, fmt.Errorf("query %d: %w", queryID, domain.ErrNotFound)
		}

		return domain.HistoryEntry{}, fmt.Errorf("query history entry: %w", err)
	}

	return entry, nil
}
