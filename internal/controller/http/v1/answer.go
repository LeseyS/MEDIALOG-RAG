package v1

import (
	"net/http"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

func (h *Handlers) Answer(w http.ResponseWriter, r *http.Request) {
	started := time.Now()

	var request dto.QueryRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	topK, ok := pickTopK(request.TopK, h.llm.MaxSections, h.llm.MaxSections)
	if !ok {
		writeError(w, http.StatusBadRequest, "top_k is above the llm section limit")

		return
	}

	answer, err := h.useCase.Answer(r.Context(), request.Query, dto.AnswerSettingsIn{
		Search:       h.searchSettings(topK),
		ContextChars: h.llm.ContextChars,
		LLMEnabled:   h.llm.Enabled,
	})
	if err != nil {
		renderError(w, r, err)

		return
	}

	entry := sectionsQueryLog(domain.QueryKindAnswer, request.Query, answer.Sections)
	entry.Degraded = answer.Degraded
	entry.Reason = answer.Reason
	entry.Model = answer.Model
	entry.PromptTokens = answer.PromptTokens
	entry.CompletionTokens = answer.CompletionTokens

	if h.search.StoreAnswers {
		entry.Answer = answer.Answer
	}

	response := dto.NewAnswerResponse(answer)
	response.QueryID = h.recordQuery(r, started, entry)

	render.JSON(w, response, http.StatusOK)
}
