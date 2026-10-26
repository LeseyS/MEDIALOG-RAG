package v1

import (
	"net/http"
	"strconv"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const planfixKeyPrefix = "planfix:"

func (h *Handlers) SearchTasks(w http.ResponseWriter, r *http.Request) {
	started := time.Now()

	var request dto.QueryRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	topK, ok := pickTopK(request.TopK, h.search.TasksTopK, h.search.CandidateLimit)
	if !ok {
		writeError(w, http.StatusBadRequest, "top_k is above the candidate limit")

		return
	}

	out, err := h.useCase.SearchTasks(r.Context(), request.Query, dto.TaskSearchSettingsIn{
		TopK:          topK,
		MinScore:      h.search.TasksMinScore,
		MaxQueryChars: h.search.MaxQueryChars,
	})
	if err != nil {
		renderError(w, r, err)

		return
	}

	entry := dto.QueryLogIn{
		Kind:     domain.QueryKindTasks,
		Query:    request.Query,
		Sections: len(out.Tasks),
		Degraded: out.Degraded,
		Reason:   out.Reason,
	}

	if len(out.Tasks) > 0 {
		entry.TopSectionKey = planfixKeyPrefix + strconv.Itoa(out.Tasks[0].TaskID)
		entry.TopScore = out.Tasks[0].Score
	}

	response := dto.NewTaskSearchResponse(out)
	response.QueryID = h.recordQuery(r, started, entry)

	render.JSON(w, response, http.StatusOK)
}
