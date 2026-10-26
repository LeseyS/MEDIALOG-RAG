package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const planfixKeyPrefix = "planfix:"

func (h *Handlers) SearchTasks(w http.ResponseWriter, r *http.Request) {
	started := time.Now()

	var request dto.TaskSearchRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		render.JSON(w, dto.ErrorResponse{Error: "malformed json"}, http.StatusBadRequest)

		return
	}

	topK := h.search.TasksTopK
	if request.TopK > 0 {
		topK = request.TopK
	}

	if topK > h.search.CandidateLimit {
		render.JSON(w, dto.ErrorResponse{Error: "top_k is above the candidate limit"}, http.StatusBadRequest)

		return
	}

	out, err := h.useCase.SearchTasks(r.Context(), request.Query, dto.TaskSearchSettingsIn{
		TopK:     topK,
		MinScore: h.search.TasksMinScore,
	})
	if err != nil {
		renderSearchError(w, r, err)

		return
	}

	h.logTasks(out, time.Since(started))

	response := dto.NewTaskSearchResponse(out)
	response.QueryID = h.storeTaskQuery(r, request.Query, out, time.Since(started))

	render.JSON(w, response, http.StatusOK)
}

func (h *Handlers) storeTaskQuery(r *http.Request, query string, out dto.TaskSearchOut, took time.Duration) int {
	if !h.search.StoreQueries {
		return 0
	}

	entry := dto.QueryLogIn{
		Kind:     domain.QueryKindTasks,
		Query:    query,
		Sections: len(out.Tasks),
		Degraded: out.Degraded,
		Reason:   out.Reason,
		TookMS:   int(took.Milliseconds()),
		UserID:   userID(r),
	}

	if len(out.Tasks) > 0 {
		entry.TopSectionKey = planfixKeyPrefix + strconv.Itoa(out.Tasks[0].TaskID)
		entry.TopScore = out.Tasks[0].Score
	}

	return h.useCase.RecordQuery(r.Context(), entry)
}

func (h *Handlers) logTasks(out dto.TaskSearchOut, took time.Duration) {
	event := log.Info().
		Int("tasks", len(out.Tasks)).
		Bool("degraded", out.Degraded).
		Dur("took", took)

	if len(out.Tasks) > 0 {
		event = event.Int("first", out.Tasks[0].TaskID).Float64("score", out.Tasks[0].Score)
	}

	event.Msg("tasks")
}
