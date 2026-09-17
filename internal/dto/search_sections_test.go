package dto_test

import (
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func TestSearchResponseKeepsOrderAndScores(t *testing.T) {
	sections := []dto.SearchSectionsOut{
		{Key: "access", Title: "Разграничение доступа", Score: 0.03279},
		{Key: "passwords", Title: "Настройка паролей", Score: 0.01613},
	}

	got := dto.NewSearchResponse(sections)

	if len(got.Sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(got.Sections))
	}

	if got.Sections[0].Key != "access" || got.Sections[1].Key != "passwords" {
		t.Errorf("order = %q, %q", got.Sections[0].Key, got.Sections[1].Key)
	}

	if got.Sections[0].Score != 0.03279 {
		t.Errorf("score = %v, want 0.03279", got.Sections[0].Score)
	}
}

func TestSearchResponseTurnsImagesIntoLinks(t *testing.T) {
	sections := []dto.SearchSectionsOut{
		{
			Key: "actionlog",
			Images: []domain.Image{
				{ID: 17, ImageKey: "log_01.png", StoredPath: "data/images/log_01.png", Caption: "подпись"},
				{ID: 42, ImageKey: "log_02.png", StoredPath: "data/images/log_02.png"},
			},
		},
	}

	images := dto.NewSearchResponse(sections).Sections[0].Images

	if len(images) != 2 {
		t.Fatalf("images = %d, want 2", len(images))
	}

	if images[0].URL != "/api/v1/images/17" || images[1].URL != "/api/v1/images/42" {
		t.Errorf("urls = %q, %q", images[0].URL, images[1].URL)
	}

	if images[0].Caption != "подпись" {
		t.Errorf("caption = %q", images[0].Caption)
	}
}

func TestSearchResponseNeverReturnsNilSlices(t *testing.T) {
	got := dto.NewSearchResponse(nil)

	if got.Sections == nil {
		t.Error("sections = nil, want an empty slice so that json renders []")
	}

	withoutImages := dto.NewSearchResponse([]dto.SearchSectionsOut{{Key: "passwords"}})

	if withoutImages.Sections[0].Images == nil {
		t.Error("images = nil, want an empty slice so that json renders []")
	}
}
