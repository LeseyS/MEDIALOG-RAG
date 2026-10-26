package v1

import (
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func sectionsQueryLog(kind, query string, sections []dto.SectionHitOut) dto.QueryLogIn {
	entry := dto.QueryLogIn{Kind: kind, Query: query, Sections: len(sections)}

	if len(sections) > 0 {
		entry.TopSectionKey = sections[0].Key
		entry.TopScore = sections[0].Score
	}

	return entry
}

func (h *Handlers) recordQuery(r *http.Request, started time.Time, entry dto.QueryLogIn) int {
	took := time.Since(started)
	entry.TookMS = int(took.Milliseconds())

	log.Info().
		Int("found", entry.Sections).
		Str("first", entry.TopSectionKey).
		Float64("score", entry.TopScore).
		Bool("degraded", entry.Degraded).
		Str("reason", entry.Reason).
		Dur("took", took).
		Msg(entry.Kind)

	if !h.search.StoreQueries {
		return 0
	}

	entry.UserID = userID(r)

	return h.useCase.RecordQuery(r.Context(), entry)
}
