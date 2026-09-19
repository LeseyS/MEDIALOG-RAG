package usecase_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

func TestSectionsByKeysKeepsInputOrder(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want []string
	}{
		{
			name: "forward order",
			keys: []string{"actionlog", "passwords", "access"},
			want: []string{"actionlog", "passwords", "access"},
		},
		{
			name: "reverse order",
			keys: []string{"access", "passwords", "actionlog"},
			want: []string{"access", "passwords", "actionlog"},
		},
		{
			name: "single key",
			keys: []string{"passwords"},
			want: []string{"passwords"},
		},
		{
			name: "unknown key is skipped without shifting the rest",
			keys: []string{"actionlog", "no-such-key", "access"},
			want: []string{"actionlog", "access"},
		},
		{
			name: "every key is unknown",
			keys: []string{"no-such-key", "no-such-key-either"},
			want: []string{},
		},
		{
			name: "empty input",
			keys: nil,
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := usecase.New(newFake(), &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{})

			got, err := uc.SectionsByKeys(context.Background(), tt.keys)
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}

			keys := make([]string, 0, len(got))
			for _, section := range got {
				keys = append(keys, section.Key)
			}

			if !slices.Equal(keys, tt.want) {
				t.Errorf("order = %q, want %q", keys, tt.want)
			}
		})
	}
}

func TestSectionsByKeysGroupsImagesPerSection(t *testing.T) {
	uc := usecase.New(newFake(), &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{})

	got, err := uc.SectionsByKeys(context.Background(), []string{"passwords", "actionlog", "access"})
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	want := map[string][]string{
		"passwords": {},
		"actionlog": {"log_01.png", "log_02.png"},
		"access":    {"access_01.png"},
	}

	for _, section := range got {
		keys := make([]string, 0, len(section.Images))
		for _, img := range section.Images {
			keys = append(keys, img.ImageKey)
		}

		if !slices.Equal(keys, want[section.Key]) {
			t.Errorf("section %q: images = %q, want %q", section.Key, keys, want[section.Key])
		}
	}
}

func TestSectionsByKeysFetchesImagesInOneCall(t *testing.T) {
	fake := newFake()
	uc := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{})

	if _, err := uc.SectionsByKeys(context.Background(), []string{"passwords", "actionlog", "access"}); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if len(fake.requestedIDs) != 1 {
		t.Fatalf("images requested %d times, want 1", len(fake.requestedIDs))
	}

	if len(fake.requestedIDs[0]) != 3 {
		t.Errorf("requested ids = %v, want three", fake.requestedIDs[0])
	}
}

func TestSectionsByKeysCopiesSectionFields(t *testing.T) {
	uc := usecase.New(newFake(), &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{})

	got, err := uc.SectionsByKeys(context.Background(), []string{"passwords"})
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	first := got[0]
	if first.Title != "Настройка паролей" {
		t.Errorf("title = %q", first.Title)
	}
	if first.ChmLink != "ms-its:MEDIALOG.chm::/passwords.htm" {
		t.Errorf("chm link = %q", first.ChmLink)
	}
	if first.SourcePath != "passwords.htm" {
		t.Errorf("source path = %q", first.SourcePath)
	}
	if first.Version != "V082025" {
		t.Errorf("version = %q", first.Version)
	}
	if len(first.Breadcrumbs) != 2 {
		t.Errorf("breadcrumbs = %q", first.Breadcrumbs)
	}
}

func TestSectionsByKeysPropagatesErrors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fakePostgres)
	}{
		{name: "sections read fails", setup: func(f *fakePostgres) { f.sectionsErr = errAdapter }},
		{name: "images read fails", setup: func(f *fakePostgres) { f.imagesErr = errAdapter }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			tt.setup(fake)

			_, err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SectionsByKeys(context.Background(), []string{"passwords"})
			if !errors.Is(err, errAdapter) {
				t.Errorf("error = %v, want wrapped adapter failure", err)
			}
		})
	}
}
