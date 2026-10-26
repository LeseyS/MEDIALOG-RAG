package usecase

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) rankedKeys(ctx context.Context, query string, settings dto.SearchSettingsIn) ([]domain.ScoredKey, error) {
	queries := []string{query}

	if settings.Rewrite {
		queries = append(queries, uc.rewriteQuery(ctx, query, settings.RewriteVariants)...)
	}

	vectors, err := uc.embedder.EmbedQueries(ctx, queries)
	if err != nil {
		log.Warn().Err(err).Msg("usecase: embedder unavailable, falling back to full-text search")

		return uc.searchOnce(ctx, domain.SearchParams{
			Query:          query,
			CandidateLimit: settings.CandidateLimit,
			TopK:           settings.TopK,
			RRFConstant:    settings.RRFConstant,
		})
	}

	lists := make([][]domain.ScoredKey, 0, len(vectors))

	for _, vector := range vectors {
		found, err := uc.searchOnce(ctx, domain.SearchParams{
			Vector:         vector,
			CandidateLimit: settings.CandidateLimit,
			TopK:           settings.TopK,
			RRFConstant:    settings.RRFConstant,
		})
		if err != nil {
			return nil, err
		}

		lists = append(lists, found)
	}

	if len(lists) == 1 {
		return lists[0], nil
	}

	weights := make([]float64, len(lists))
	weights[0] = 1

	for i := 1; i < len(weights); i++ {
		weights[i] = settings.RewriteWeight
	}

	return domain.FuseByRank(lists, weights, settings.RRFConstant, settings.TopK), nil
}

func (uc *UseCase) searchOnce(ctx context.Context, params domain.SearchParams) ([]domain.ScoredKey, error) {
	found, err := uc.postgres.SearchSections(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("postgres.SearchSections: %w", err)
	}

	return found, nil
}

func checkQuery(query string, maxChars int) (string, error) {
	query = strings.TrimSpace(query)

	switch {
	case query == "":
		return "", domain.ErrEmptyQuery
	case maxChars <= 0:
		return "", domain.ErrInvalidSearchSettings
	case utf8.RuneCountInString(query) > maxChars:
		return "", domain.ErrQueryTooLong
	}

	return query, nil
}

func (uc *UseCase) SearchSections(ctx context.Context, query string, settings dto.SearchSettingsIn) ([]dto.SearchSectionsOut, error) {
	query, err := checkQuery(query, settings.MaxQueryChars)
	if err != nil {
		return nil, err
	}

	if settings.TopK <= 0 || settings.CandidateLimit < settings.TopK || settings.RRFConstant <= 0 {
		return nil, domain.ErrInvalidSearchSettings
	}

	scored, err := uc.rankedKeys(ctx, query, settings)
	if err != nil {
		return nil, err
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
