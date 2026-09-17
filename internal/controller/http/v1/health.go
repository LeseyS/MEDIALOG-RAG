package v1

import (
	"context"
	"net/http"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const healthTimeout = 3 * time.Second

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
	defer cancel()

	response := dto.NewHealthResponse(h.useCase.Health(ctx))

	status := http.StatusOK
	if response.Status == dto.StatusDown {
		status = http.StatusServiceUnavailable
	}

	render.JSON(w, response, status)
}
