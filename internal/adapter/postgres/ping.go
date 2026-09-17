package postgres

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) Ping(ctx context.Context) error {
	txOrPool := transaction.TryExtractTX(ctx)

	var alive int

	if err := txOrPool.QueryRow(ctx, `select 1`).Scan(&alive); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	return nil
}
