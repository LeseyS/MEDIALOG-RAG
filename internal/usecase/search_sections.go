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

func (uc *UseCase) SearchSections(ctx context.Context, query string, settings dto.SearchSettingsIn) ([]dto.SectionHitOut, error) {
	query, err := checkQuery(query, settings.MaxQueryChars)
	if err != nil {
		return nil, err
	}

	if settings.TopK <= 0 || settings.CandidateLimit < settings.TopK || settings.RRFConstant <= 0 {
		return nil, domain.ErrInvalidSearchSettings
	}

	hits, err := uc.rankSections(ctx, query, settings)
	if err != nil {
		return nil, err
	}

	if len(hits) == 0 {
		return nil, nil
	}

	keys := make([]string, 0, len(hits))
	for _, hit := range hits {
		keys = append(keys, hit.Key)
	}

	sections, err := uc.postgres.SectionsByKeys(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("postgres.SectionsByKeys: %w", err)
	}

	byKey := make(map[string]domain.Section, len(sections))
	ids := make([]int, 0, len(sections))

	for _, section := range sections {
		byKey[section.Key] = section
		ids = append(ids, section.ID)
	}

	images, err := uc.postgres.ImagesBySectionIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("postgres.ImagesBySectionIDs: %w", err)
	}

	out := make([]dto.SectionHitOut, 0, len(hits))

	for _, hit := range hits {
		section, ok := byKey[hit.Key]
		if !ok {
			continue
		}

		out = append(out, dto.SectionHitOut{
			SectionID:    section.ID,
			ChunkOrdinal: hit.ChunkOrdinal,
			Key:          section.Key,
			Title:        section.Title,
			Breadcrumbs:  section.Breadcrumbs,
			Markdown:     section.Markdown,
			SourcePath:   section.SourcePath,
			ChmLink:      section.ChmLink,
			Images:       images[section.ID],
			Score:        hit.Score,
		})
	}

	return out, nil
}

func (uc *UseCase) rankSections(ctx context.Context, query string, settings dto.SearchSettingsIn) ([]domain.SectionHit, error) {
	params := domain.SectionSearchParams{
		CandidateLimit: settings.CandidateLimit,
		TopK:           settings.TopK,
		RRFConstant:    settings.RRFConstant,
	}

	queries := []string{query}
	if settings.Rewrite {
		queries = append(queries, uc.rewriteQuery(ctx, query, settings.RewriteVariants)...)
	}

	vectors, err := uc.embedder.Embed(ctx, queries)
	if err != nil {
		log.Warn().Err(err).Msg("usecase: embedder unavailable, falling back to full-text search")

		params.Query = query

		return uc.searchSections(ctx, params)
	}

	lists := make([][]domain.SectionHit, 0, len(vectors))
	weights := make([]float64, 0, len(vectors))

	for i, vector := range vectors {
		params.Vector = vector

		hits, err := uc.searchSections(ctx, params)
		if err != nil {
			return nil, err
		}

		lists = append(lists, hits)
		weights = append(weights, rewriteWeight(i, settings.RewriteWeight))
	}

	if len(lists) == 1 {
		return lists[0], nil
	}

	return domain.FuseByRank(lists, weights, settings.RRFConstant, settings.TopK), nil
}

func (uc *UseCase) searchSections(ctx context.Context, params domain.SectionSearchParams) ([]domain.SectionHit, error) {
	hits, err := uc.postgres.SearchSections(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("postgres.SearchSections: %w", err)
	}

	return hits, nil
}

func rewriteWeight(index int, weight float64) float64 {
	if index == 0 {
		return 1
	}

	return weight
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
