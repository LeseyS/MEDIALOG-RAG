package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

func (h *Handlers) SearchSections(w http.ResponseWriter, r *http.Request) {
	started := time.Now()

	var request dto.SearchRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		render.JSON(w, dto.ErrorResponse{Error: "malformed json"}, http.StatusBadRequest)

		return
	}

	topK := h.search.TopK
	if request.TopK > 0 {
		topK = request.TopK
	}

	if topK > h.search.CandidateLimit {
		render.JSON(w, dto.ErrorResponse{Error: "top_k is above the candidate limit"}, http.StatusBadRequest)

		return
	}

	sections, err := h.useCase.SearchSections(r.Context(), request.Query, dto.SearchSettingsIn{
		CandidateLimit: h.search.CandidateLimit,
		TopK:           topK,
		RRFConstant:    h.search.RRFConstant,
	})
	if err != nil {
		renderSearchError(w, r, err)

		return
	}

	h.logQuery(request.Query, sections, time.Since(started))

	queryID := h.storeQuery(r, dto.QueryLogIn{
		Kind:     domain.QueryKindSearch,
		Query:    request.Query,
		Sections: len(sections),
		TookMS:   int(time.Since(started).Milliseconds()),
		UserID:   userID(r),
	}, sections)

	response := dto.NewSearchResponse(sections)
	response.QueryID = queryID

	render.JSON(w, response, http.StatusOK)
}

func userID(r *http.Request) int {
	user, ok := UserFrom(r.Context())
	if !ok {
		return 0
	}

	return user.ID
}

func (h *Handlers) storeQuery(r *http.Request, entry dto.QueryLogIn, sections []dto.SearchSectionsOut) int {
	if !h.search.StoreQueries {
		return 0
	}

	if len(sections) > 0 {
		entry.TopSectionKey = sections[0].Key
		entry.TopScore = sections[0].Score
	}

	return h.useCase.RecordQuery(r.Context(), entry)
}

func (h *Handlers) logQuery(query string, sections []dto.SearchSectionsOut, took time.Duration) {
	if !h.search.LogQueries {
		return
	}

	event := log.Info().
		Str("query", query).
		Int("sections", len(sections)).
		Dur("took", took)

	if len(sections) > 0 {
		event = event.Str("first", sections[0].Key).Float64("score", sections[0].Score)
	}

	event.Msg("search")
}

func renderSearchError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrEmptyQuery):
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrEmptyQuery.Error()}, http.StatusBadRequest)
	case errors.Is(err, domain.ErrInvalidSearchSettings):
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrInvalidSearchSettings.Error()}, http.StatusBadRequest)
	default:
		_ = render.Error(r.Context(), err, "v1.SearchSections")

		render.JSON(w, dto.ErrorResponse{Error: "search failed"}, http.StatusInternalServerError)
	}
}
