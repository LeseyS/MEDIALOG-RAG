package usecase

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) SectionsByKeys(ctx context.Context, keys []string) ([]dto.SectionsByKeysOut, error) {
	sections, err := uc.postgres.SectionsByKeys(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("postgres.SectionsByKeys: %w", err)
	}

	var sectionIDs []int
	byKey := make(map[string]domain.Section, len(sections))

	for _, section := range sections {
		sectionIDs = append(sectionIDs, section.ID)
		byKey[section.Key] = section
	}

	sortSection := make([]domain.Section, 0, len(keys))
	for _, key := range keys {
		section, ok := byKey[key]
		if !ok {
			continue
		}
		sortSection = append(sortSection, section)
	}

	imgs, err := uc.postgres.ImagesBySectionIDs(ctx, sectionIDs)
	if err != nil {
		return nil, fmt.Errorf("postgres.ImagesBySectionIDs: %w", err)
	}

	out := make([]dto.SectionsByKeysOut, 0, len(sections))
	for _, section := range sortSection {
		out = append(out, dto.SectionsByKeysOut{
			SectionID:   section.ID,
			Title:       section.Title,
			Key:         section.Key,
			Breadcrumbs: section.Breadcrumbs,
			Markdown:    section.Markdown,
			SourcePath:  section.SourcePath,
			ChmLink:     section.ChmLink,
			Version:     section.Version,
			Images:      imgs[section.ID],
		})
	}

	return out, nil
}
