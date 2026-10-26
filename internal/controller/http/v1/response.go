package v1

import (
	"errors"
	"net/http"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/logger"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

func writeError(w http.ResponseWriter, status int, message string) {
	render.JSON(w, dto.ErrorResponse{Error: message}, status)
}

func renderError(w http.ResponseWriter, r *http.Request, err error) {
	known := []struct {
		err    error
		status int
	}{
		{domain.ErrEmptyQuery, http.StatusBadRequest},
		{domain.ErrQueryTooLong, http.StatusBadRequest},
		{domain.ErrInvalidSearchSettings, http.StatusBadRequest},
		{domain.ErrPasswordTooShort, http.StatusBadRequest},
		{domain.ErrPasswordTooLong, http.StatusBadRequest},
		{domain.ErrInvalidCredentials, http.StatusUnauthorized},
		{domain.ErrUnauthorized, http.StatusUnauthorized},
		{domain.ErrNotFound, http.StatusNotFound},
		{domain.ErrTooManyAttempts, http.StatusTooManyRequests},
	}

	for _, k := range known {
		if errors.Is(err, k.err) {
			writeError(w, k.status, k.err.Error())

			return
		}
	}

	logger.SetError(r.Context(), err)
	writeError(w, http.StatusInternalServerError, "internal error")
}
