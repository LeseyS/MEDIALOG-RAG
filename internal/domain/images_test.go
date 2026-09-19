package domain_test

import (
	"strings"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

func TestMarkImagesGivesFiguresAnIdentifier(t *testing.T) {
	images := []domain.Image{
		{ID: 8387, ImageKey: "mediafin_coupons_02.png", Caption: "Рисунок 11.1.4. Создание талона"},
		{ID: 8385, ImageKey: "286.png"},
	}

	text := "Нажмите кнопку [Рисунок: 286.png] и сохраните.\n\n" +
		"[Рисунок: mediafin_coupons_02.png — Рисунок 11.1.4. Создание талона]"

	got := domain.MarkImages(text, images)

	if !strings.Contains(got, "[рисунок 8387: Рисунок 11.1.4. Создание талона]") {
		t.Errorf("figure is not marked with its id: %q", got)
	}

	if !strings.Contains(got, "[Рисунок: 286.png]") {
		t.Errorf("icon must stay as it was: %q", got)
	}
}

func TestMarkImagesLeavesUnknownFilesAlone(t *testing.T) {
	text := "[Рисунок: missing.png — подпись]"

	got := domain.MarkImages(text, []domain.Image{{ID: 1, ImageKey: "other.png", Caption: "подпись"}})

	if got != text {
		t.Errorf("text = %q, want it untouched when the file is not among the images", got)
	}
}

func TestMarkImagesHandlesEmptyInput(t *testing.T) {
	if got := domain.MarkImages("текст", nil); got != "текст" {
		t.Errorf("text = %q, want it untouched", got)
	}
}

func TestImageIsIcon(t *testing.T) {
	tests := []struct {
		name  string
		image domain.Image
		want  bool
	}{
		{name: "no caption", image: domain.Image{ImageKey: "286.png"}, want: true},
		{name: "blank caption", image: domain.Image{ImageKey: "286.png", Caption: "   "}, want: true},
		{name: "real figure", image: domain.Image{ImageKey: "a.png", Caption: "Рисунок 1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.image.IsIcon(); got != tt.want {
				t.Errorf("IsIcon = %t, want %t", got, tt.want)
			}
		})
	}
}
