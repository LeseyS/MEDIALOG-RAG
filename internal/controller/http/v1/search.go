package v1

import (
	"net/http"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

func (h *Handlers) SearchSections(w http.ResponseWriter, r *http.Request) {
	started := time.Now()

	var request dto.QueryRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	topK, ok := pickTopK(request.TopK, h.search.TopK, h.search.CandidateLimit)
	if !ok {
		writeError(w, http.StatusBadRequest, "top_k is above the candidate limit")

		return
	}

	sections, err := h.useCase.SearchSections(r.Context(), request.Query, h.searchSettings(topK))
	if err != nil {
		renderError(w, r, err)

		return
	}

	response := dto.NewSearchResponse(sections)
	response.QueryID = h.recordQuery(r, started, sectionsQueryLog(domain.QueryKindSearch, request.Query, sections))

	render.JSON(w, response, http.StatusOK)
}

func (h *Handlers) searchSettings(topK int) dto.SearchSettingsIn {
	return dto.SearchSettingsIn{
		CandidateLimit:  h.search.CandidateLimit,
		TopK:            topK,
		RRFConstant:     h.search.RRFConstant,
		Rewrite:         h.search.Rewrite,
		RewriteVariants: h.search.RewriteVariants,
		RewriteWeight:   h.search.RewriteWeight,
		MaxQueryChars:   h.search.MaxQueryChars,
	}
}
