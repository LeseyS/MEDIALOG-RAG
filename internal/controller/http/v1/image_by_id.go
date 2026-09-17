package v1

import (
	"errors"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const imageCacheControl = "public, max-age=86400"

func (h *Handlers) ImageByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		render.JSON(w, dto.ErrorResponse{Error: "invalid image id"}, http.StatusBadRequest)

		return
	}

	image, err := h.useCase.ImageByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			render.JSON(w, dto.ErrorResponse{Error: "image not found"}, http.StatusNotFound)

			return
		}

		_ = render.Error(r.Context(), err, "v1.ImageByID")

		render.JSON(w, dto.ErrorResponse{Error: "image lookup failed"}, http.StatusInternalServerError)

		return
	}

	w.Header().Set("Cache-Control", imageCacheControl)

	http.ServeFile(w, r, filepath.Join(h.help.ImagesDir, filepath.Base(image.ImageKey)))
}
