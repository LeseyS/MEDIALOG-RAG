package usecase

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) SectionByKey(ctx context.Context, key string) (dto.SectionByKeyOut, error) {
	section, err := uc.postgres.SectionByKey(ctx, key)
	if err != nil {
		return dto.SectionByKeyOut{}, fmt.Errorf("postgres.SectionByKey: %w", err)
	}

	img, err := uc.postgres.ImagesBySectionIDs(ctx, []int{section.ID})
	if err != nil {
		return dto.SectionByKeyOut{}, fmt.Errorf("postgres.ImagesBySectionIDs: %w", err)
	}

	return dto.SectionByKeyOut{
		Key:         section.Key,
		Title:       section.Title,
		Breadcrumbs: section.Breadcrumbs,
		Markdown:    section.Markdown,
		SourcePath:  section.SourcePath,
		ChmLink:     section.ChmLink,
		Version:     section.Version,
		Images:      img[section.ID],
	}, nil
}
