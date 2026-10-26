package usecase

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) SaveFeedback(ctx context.Context, in dto.FeedbackIn) error {
	if in.QueryID <= 0 || in.UserID <= 0 {
		return domain.ErrNotFound
	}

	owned, err := uc.postgres.QueryOwned(ctx, in.QueryID, in.UserID)
	if err != nil {
		return fmt.Errorf("postgres.QueryOwned: %w", err)
	}

	if !owned {
		return fmt.Errorf("query %d: %w", in.QueryID, domain.ErrNotFound)
	}

	if in.Helpful == nil {
		if err := uc.postgres.DeleteFeedback(ctx, in.QueryID, in.UserID); err != nil {
			return fmt.Errorf("postgres.DeleteFeedback: %w", err)
		}

		return nil
	}

	feedback := domain.Feedback{
		QueryID: in.QueryID,
		UserID:  in.UserID,
		Helpful: *in.Helpful,
		Comment: in.Comment,
	}

	if err := uc.postgres.SaveFeedback(ctx, feedback); err != nil {
		return fmt.Errorf("postgres.SaveFeedback: %w", err)
	}

	return nil
}
