package v1

import (
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/go-chi/chi/v5"
)

const imageCacheControl = "public, max-age=86400"

func (h *Handlers) ImageByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid image id")

		return
	}

	image, err := h.useCase.ImageByID(r.Context(), id)
	if err != nil {
		renderError(w, r, err)

		return
	}

	w.Header().Set("Cache-Control", imageCacheControl)

	http.ServeFile(w, r, filepath.Join(h.help.ImagesDir, filepath.Base(image.ImageKey)))
}
