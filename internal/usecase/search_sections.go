package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) SearchSections(ctx context.Context, query string, settings dto.SearchSettingsIn) ([]dto.SearchSectionsOut, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, domain.ErrEmptyQuery
	}

	if settings.TopK <= 0 || settings.CandidateLimit < settings.TopK || settings.RRFConstant <= 0 {
		return nil, domain.ErrInvalidSearchSettings
	}

	vector, err := uc.embedder.EmbedQuery(ctx, query)
	if err != nil {
		log.Warn().Err(err).Msg("usecase: embedder unavailable, falling back to full-text search")

		vector = nil
	}

	scored, err := uc.postgres.SearchSections(ctx, domain.SearchParams{
		Vector:         vector,
		Query:          query,
		CandidateLimit: settings.CandidateLimit,
		TopK:           settings.TopK,
		RRFConstant:    settings.RRFConstant,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres.SearchSections: %w", err)
	}

	if len(scored) == 0 {
		return nil, nil
	}

	keys := make([]string, 0, len(scored))
	hitByKey := make(map[string]domain.ScoredKey, len(scored))

	for _, hit := range scored {
		keys = append(keys, hit.Key)
		hitByKey[hit.Key] = hit
	}

	sections, err := uc.SectionsByKeys(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("uc.SectionsByKeys: %w", err)
	}

	out := make([]dto.SearchSectionsOut, 0, len(sections))

	for _, section := range sections {
		out = append(out, dto.SearchSectionsOut{
			Key:          section.Key,
			Title:        section.Title,
			Breadcrumbs:  section.Breadcrumbs,
			Markdown:     section.Markdown,
			SourcePath:   section.SourcePath,
			ChmLink:      section.ChmLink,
			Version:      section.Version,
			Images:       section.Images,
			Score:        hitByKey[section.Key].Score,
			SectionID:    section.SectionID,
			ChunkOrdinal: hitByKey[section.Key].ChunkOrdinal,
		})
	}

	return out, nil
}
