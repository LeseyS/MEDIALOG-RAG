package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const (
	historyDefaultLimit = 50
	historyMaxLimit     = 200
)

func (h *Handlers) History(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrUnauthorized.Error()}, http.StatusUnauthorized)

		return
	}

	limit := historyDefaultLimit

	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > historyMaxLimit {
			render.JSON(w, dto.ErrorResponse{Error: "invalid limit"}, http.StatusBadRequest)

			return
		}

		limit = parsed
	}

	items, err := h.useCase.History(r.Context(), user.ID, limit)
	if err != nil {
		_ = render.Error(r.Context(), err, "v1.History")

		render.JSON(w, dto.ErrorResponse{Error: "history failed"}, http.StatusInternalServerError)

		return
	}

	render.JSON(w, dto.NewHistoryResponse(items), http.StatusOK)
}

func (h *Handlers) HistoryEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrUnauthorized.Error()}, http.StatusUnauthorized)

		return
	}

	queryID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || queryID <= 0 {
		render.JSON(w, dto.ErrorResponse{Error: "invalid query id"}, http.StatusBadRequest)

		return
	}

	item, err := h.useCase.HistoryEntry(r.Context(), queryID, user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			render.JSON(w, dto.ErrorResponse{Error: "query not found"}, http.StatusNotFound)

			return
		}

		_ = render.Error(r.Context(), err, "v1.HistoryEntry")

		render.JSON(w, dto.ErrorResponse{Error: "history failed"}, http.StatusInternalServerError)

		return
	}

	render.JSON(w, dto.NewHistoryItemResponse(item), http.StatusOK)
}
