package v1

import (
	"net/http"
	"unicode/utf8"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

const commentMaxRunes = 2000

func (h *Handlers) Feedback(w http.ResponseWriter, r *http.Request) {
	var request dto.FeedbackRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	if request.QueryID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid query id")

		return
	}

	if utf8.RuneCountInString(request.Comment) > commentMaxRunes {
		writeError(w, http.StatusBadRequest, "comment is too long")

		return
	}

	err := h.useCase.SaveFeedback(r.Context(), dto.FeedbackIn{
		QueryID: request.QueryID,
		UserID:  userID(r),
		Helpful: request.Helpful,
		Comment: request.Comment,
	})
	if err != nil {
		renderError(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
