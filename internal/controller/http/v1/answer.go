package v1

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

func (h *Handlers) Answer(w http.ResponseWriter, r *http.Request) {
	started := time.Now()

	var request dto.AnswerRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		render.JSON(w, dto.ErrorResponse{Error: "malformed json"}, http.StatusBadRequest)

		return
	}

	topK := h.llm.MaxSections
	if request.TopK > 0 {
		topK = request.TopK
	}

	if topK > h.search.CandidateLimit {
		render.JSON(w, dto.ErrorResponse{Error: "top_k is above the candidate limit"}, http.StatusBadRequest)

		return
	}

	answer, err := h.useCase.Answer(r.Context(), request.Query, dto.AnswerSettingsIn{
		Search: dto.SearchSettingsIn{
			CandidateLimit: h.search.CandidateLimit,
			TopK:           topK,
			RRFConstant:    h.search.RRFConstant,
		},
		MaxSections:  topK,
		ContextChars: h.llm.ContextChars,
		LLMEnabled:   h.llm.Enabled,
	})
	if err != nil {
		renderSearchError(w, r, err)

		return
	}

	h.logAnswer(request.Query, answer, time.Since(started))

	queryID := h.storeQuery(r, dto.QueryLogIn{
		Kind:             domain.QueryKindAnswer,
		Query:            request.Query,
		Sections:         len(answer.Sections),
		Degraded:         answer.Degraded,
		Reason:           answer.Reason,
		Model:            answer.Model,
		PromptTokens:     answer.PromptTokens,
		CompletionTokens: answer.CompletionTokens,
		TookMS:           int(time.Since(started).Milliseconds()),
		Answer:           h.storedAnswer(answer.Answer),
		UserID:           userID(r),
	}, answer.Sections)

	response := dto.NewAnswerResponse(answer)
	response.QueryID = queryID

	render.JSON(w, response, http.StatusOK)
}

func (h *Handlers) storedAnswer(answer string) string {
	if !h.search.StoreAnswers {
		return ""
	}

	return answer
}

func (h *Handlers) logAnswer(query string, answer dto.AnswerOut, took time.Duration) {
	if !h.search.LogQueries {
		return
	}

	event := log.Info().
		Str("query", query).
		Int("sections", len(answer.Sections)).
		Bool("degraded", answer.Degraded).
		Dur("took", took)

	if answer.Reason != "" {
		event = event.Str("reason", answer.Reason)
	}

	if len(answer.Sections) > 0 {
		event = event.Str("first", answer.Sections[0].Key)
	}

	event.Msg("answer")
}
