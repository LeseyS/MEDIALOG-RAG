package postgres

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

type Postgres struct{}

func New() *Postgres {
	return &Postgres{}
}

func (p *Postgres) Ping(ctx context.Context) error {
	var alive int

	if err := transaction.TryExtractTX(ctx).QueryRow(ctx, `select 1`).Scan(&alive); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	return nil
}

func (p *Postgres) InTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, inside := transaction.TryExtractTX(ctx).(*transaction.Transaction); inside {
		return fn(ctx)
	}

	if err := transaction.Wrap(ctx, fn); err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	return nil
}

func vectorLiteral(vector []float32) string {
	var builder strings.Builder

	builder.Grow(len(vector)*12 + 2)
	builder.WriteByte('[')

	for i, value := range vector {
		if i > 0 {
			builder.WriteByte(',')
		}

		builder.WriteString(strconv.FormatFloat(float64(value), 'f', -1, 32))
	}

	builder.WriteByte(']')

	return builder.String()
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

func nullableTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}

	return value
}

func nonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}

	return values
}
