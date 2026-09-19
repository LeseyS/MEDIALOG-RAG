package usecase_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

func TestSectionByKeyCopiesSectionFields(t *testing.T) {
	got, err := usecase.New(newFake(), &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SectionByKey(context.Background(), "passwords")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if got.Key != "passwords" {
		t.Errorf("key = %q", got.Key)
	}
	if got.Title != "Настройка паролей" {
		t.Errorf("title = %q", got.Title)
	}
	if got.SourcePath != "passwords.htm" {
		t.Errorf("source path = %q", got.SourcePath)
	}
	if got.ChmLink != "ms-its:MEDIALOG.chm::/passwords.htm" {
		t.Errorf("chm link = %q", got.ChmLink)
	}
	if got.Version != "V082025" {
		t.Errorf("version = %q", got.Version)
	}
	if got.Markdown == "" {
		t.Error("markdown is empty")
	}
}

func TestSectionByKeyReturnsOwnImages(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want []string
	}{
		{name: "section with two images", key: "actionlog", want: []string{"log_01.png", "log_02.png"}},
		{name: "section with one image", key: "access", want: []string{"access_01.png"}},
		{name: "section without images", key: "passwords", want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := usecase.New(newFake(), &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SectionByKey(context.Background(), tt.key)
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}

			keys := make([]string, 0, len(got.Images))
			for _, img := range got.Images {
				keys = append(keys, img.ImageKey)
			}

			if !slices.Equal(keys, tt.want) {
				t.Errorf("images = %q, want %q", keys, tt.want)
			}
		})
	}
}

func TestSectionByKeyFetchesImagesOfOneSection(t *testing.T) {
	fake := newFake()

	if _, err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SectionByKey(context.Background(), "actionlog"); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if len(fake.requestedIDs) != 1 {
		t.Fatalf("images requested %d times, want 1", len(fake.requestedIDs))
	}

	if !slices.Equal(fake.requestedIDs[0], []int{2}) {
		t.Errorf("requested ids = %v, want [2]", fake.requestedIDs[0])
	}
}

func TestSectionByKeyPropagatesErrors(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		setup func(*fakePostgres)
		want  error
	}{
		{
			name: "section is missing",
			key:  "no-such-key",
			want: domain.ErrNotFound,
		},
		{
			name:  "section read fails",
			key:   "passwords",
			setup: func(f *fakePostgres) { f.sectionsErr = errAdapter },
			want:  errAdapter,
		},
		{
			name:  "images read fails",
			key:   "passwords",
			setup: func(f *fakePostgres) { f.imagesErr = errAdapter },
			want:  errAdapter,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			if tt.setup != nil {
				tt.setup(fake)
			}

			_, err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SectionByKey(context.Background(), tt.key)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want wrapped %v", err, tt.want)
			}
		})
	}
}
