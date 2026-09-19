package v1

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const commentMaxRunes = 2000

func (h *Handlers) Feedback(w http.ResponseWriter, r *http.Request) {
	var request dto.FeedbackRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		render.JSON(w, dto.ErrorResponse{Error: "malformed json"}, http.StatusBadRequest)

		return
	}

	if request.QueryID <= 0 {
		render.JSON(w, dto.ErrorResponse{Error: "invalid query id"}, http.StatusBadRequest)

		return
	}

	if len([]rune(request.Comment)) > commentMaxRunes {
		render.JSON(w, dto.ErrorResponse{Error: "comment is too long"}, http.StatusBadRequest)

		return
	}

	err := h.useCase.SaveFeedback(r.Context(), dto.FeedbackIn{
		QueryID: request.QueryID,
		UserID:  userID(r),
		Helpful: request.Helpful,
		Comment: request.Comment,
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			render.JSON(w, dto.ErrorResponse{Error: "query not found"}, http.StatusNotFound)

			return
		}

		_ = render.Error(r.Context(), err, "v1.Feedback")

		render.JSON(w, dto.ErrorResponse{Error: "feedback failed"}, http.StatusInternalServerError)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
