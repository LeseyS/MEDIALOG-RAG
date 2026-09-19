package usecase

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) History(ctx context.Context, userID, limit int) ([]dto.HistoryItemOut, error) {
	entries, err := uc.postgres.HistoryByUser(ctx, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("postgres.HistoryByUser: %w", err)
	}

	out := make([]dto.HistoryItemOut, 0, len(entries))

	for _, entry := range entries {
		out = append(out, dto.HistoryItemOut(entry))
	}

	return out, nil
}

func (uc *UseCase) HistoryEntry(ctx context.Context, queryID, userID int) (dto.HistoryItemOut, error) {
	entry, err := uc.postgres.HistoryEntry(ctx, queryID, userID)
	if err != nil {
		return dto.HistoryItemOut{}, fmt.Errorf("postgres.HistoryEntry: %w", err)
	}

	return dto.HistoryItemOut(entry), nil
}
