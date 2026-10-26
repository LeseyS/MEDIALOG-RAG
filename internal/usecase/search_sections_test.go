package usecase_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

var searchSettings = dto.SearchSettingsIn{CandidateLimit: 50, TopK: 5, RRFConstant: 60, MaxQueryChars: 2000}

func fakeWithHits(hits ...domain.SectionHit) *fakePostgres {
	fake := newFake()
	fake.scored = hits

	return fake
}

func TestSearchReturnsSectionsInRankedOrder(t *testing.T) {
	tests := []struct {
		name string
		hits []domain.SectionHit
		want []string
	}{
		{
			name: "ranked order is preserved",
			hits: []domain.SectionHit{
				{Key: "access", Score: 0.03279},
				{Key: "passwords", Score: 0.01613},
				{Key: "actionlog", Score: 0.01471},
			},
			want: []string{"access", "passwords", "actionlog"},
		},
		{
			name: "another ranking gives another order",
			hits: []domain.SectionHit{
				{Key: "actionlog", Score: 0.03175},
				{Key: "access", Score: 0.01639},
			},
			want: []string{"actionlog", "access"},
		},
		{
			name: "section missing from storage is skipped",
			hits: []domain.SectionHit{
				{Key: "passwords", Score: 0.03279},
				{Key: "no-such-key", Score: 0.02000},
				{Key: "access", Score: 0.01613},
			},
			want: []string{"passwords", "access"},
		},
		{
			name: "single hit",
			hits: []domain.SectionHit{{Key: "passwords", Score: 0.01639}},
			want: []string{"passwords"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := usecase.New(fakeWithHits(tt.hits...), &fakeEmbedder{vector: []float32{0.1, 0.2}}, &fakeLLM{}, &fakePasswords{})

			got, err := uc.SearchSections(context.Background(), "пароль пользователя", searchSettings)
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

func TestSearchKeepsScoreWithItsOwnSection(t *testing.T) {
	hits := []domain.SectionHit{
		{Key: "access", Score: 0.03279},
		{Key: "no-such-key", Score: 0.02000},
		{Key: "passwords", Score: 0.01613},
		{Key: "actionlog", Score: 0.01471},
	}

	uc := usecase.New(fakeWithHits(hits...), &fakeEmbedder{vector: []float32{0.1, 0.2}}, &fakeLLM{}, &fakePasswords{})

	got, err := uc.SearchSections(context.Background(), "пароль пользователя", searchSettings)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	want := map[string]float64{"access": 0.03279, "passwords": 0.01613, "actionlog": 0.01471}

	for _, section := range got {
		if section.Score != want[section.Key] {
			t.Errorf("section %q: score = %v, want %v", section.Key, section.Score, want[section.Key])
		}
	}
}

func TestSearchCarriesSectionPayload(t *testing.T) {
	uc := usecase.New(
		fakeWithHits(domain.SectionHit{Key: "actionlog", Score: 0.01639}),
		&fakeEmbedder{vector: []float32{0.1, 0.2}},
		&fakeLLM{},
		&fakePasswords{},
	)

	got, err := uc.SearchSections(context.Background(), "протоколирование", searchSettings)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("sections = %d, want 1", len(got))
	}

	first := got[0]

	if first.Title != "Протоколирование действий" {
		t.Errorf("title = %q", first.Title)
	}

	if first.ChmLink != "ms-its:MEDIALOG.chm::/actionlog.htm" {
		t.Errorf("chm link = %q", first.ChmLink)
	}

	images := make([]string, 0, len(first.Images))
	for _, img := range first.Images {
		images = append(images, img.ImageKey)
	}

	if !slices.Equal(images, []string{"log_01.png", "log_02.png"}) {
		t.Errorf("images = %q", images)
	}
}

func TestSearchSendsQueryAndSettingsToStorage(t *testing.T) {
	fake := fakeWithHits(domain.SectionHit{Key: "passwords", Score: 0.01639})
	embedder := &fakeEmbedder{vector: []float32{0.5, -0.25, 0.125}}

	uc := usecase.New(fake, embedder, &fakeLLM{}, &fakePasswords{})

	if _, err := uc.SearchSections(context.Background(), "  пароль пользователя  ", searchSettings); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if !slices.Equal(embedder.texts, []string{"пароль пользователя"}) {
		t.Errorf("embedded texts = %q, want the trimmed query", embedder.texts)
	}

	if len(fake.searchParams) != 1 {
		t.Fatalf("storage called %d times, want 1", len(fake.searchParams))
	}

	params := fake.searchParams[0]

	if params.Query != "" {
		t.Errorf("query = %q, want it left out while a vector is given", params.Query)
	}

	if !slices.Equal(params.Vector, embedder.vector) {
		t.Errorf("vector = %v, want %v", params.Vector, embedder.vector)
	}

	if params.CandidateLimit != searchSettings.CandidateLimit {
		t.Errorf("candidate limit = %d, want %d", params.CandidateLimit, searchSettings.CandidateLimit)
	}

	if params.TopK != searchSettings.TopK {
		t.Errorf("top k = %d, want %d", params.TopK, searchSettings.TopK)
	}

	if params.RRFConstant != searchSettings.RRFConstant {
		t.Errorf("rrf constant = %v, want %v", params.RRFConstant, searchSettings.RRFConstant)
	}
}

func TestSearchFallsBackToFullTextWhenEmbedderFails(t *testing.T) {
	fake := fakeWithHits(domain.SectionHit{Key: "passwords", Score: 0.01639})

	uc := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1, 0.2}, err: domain.ErrEmbedderUnavailable}, &fakeLLM{}, &fakePasswords{})

	got, err := uc.SearchSections(context.Background(), "пароль пользователя", searchSettings)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("sections = %d, want 1", len(got))
	}

	if len(fake.searchParams) != 1 {
		t.Fatalf("storage called %d times, want 1", len(fake.searchParams))
	}

	if fake.searchParams[0].Vector != nil {
		t.Errorf("vector = %v, want nil so that storage runs full-text only", fake.searchParams[0].Vector)
	}

	if fake.searchParams[0].Query != "пароль пользователя" {
		t.Errorf("query = %q, want the query to survive the fallback", fake.searchParams[0].Query)
	}
}

func TestSearchRejectsBadInput(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		settings dto.SearchSettingsIn
		want     error
	}{
		{name: "empty query", query: "", settings: searchSettings, want: domain.ErrEmptyQuery},
		{name: "blank query", query: "   \t\n", settings: searchSettings, want: domain.ErrEmptyQuery},
		{name: "query above the length limit", query: strings.Repeat("я", 2001), settings: searchSettings, want: domain.ErrQueryTooLong},
		{
			name:     "zero settings",
			query:    "пароль",
			settings: dto.SearchSettingsIn{},
			want:     domain.ErrInvalidSearchSettings,
		},
		{
			name:     "top k is not positive",
			query:    "пароль",
			settings: dto.SearchSettingsIn{CandidateLimit: 50, TopK: 0, RRFConstant: 60, MaxQueryChars: 2000},
			want:     domain.ErrInvalidSearchSettings,
		},
		{
			name:     "fewer candidates than requested sections",
			query:    "пароль",
			settings: dto.SearchSettingsIn{CandidateLimit: 3, TopK: 5, RRFConstant: 60, MaxQueryChars: 2000},
			want:     domain.ErrInvalidSearchSettings,
		},
		{
			name:     "rrf constant is not positive",
			query:    "пароль",
			settings: dto.SearchSettingsIn{CandidateLimit: 50, TopK: 5, RRFConstant: 0, MaxQueryChars: 2000},
			want:     domain.ErrInvalidSearchSettings,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fakeWithHits(domain.SectionHit{Key: "passwords", Score: 0.01639})
			embedder := &fakeEmbedder{vector: []float32{0.1}}

			_, err := usecase.New(fake, embedder, &fakeLLM{}, &fakePasswords{}).SearchSections(context.Background(), tt.query, tt.settings)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}

			if len(fake.searchParams) != 0 {
				t.Errorf("storage called %d times, want none", len(fake.searchParams))
			}

			if len(embedder.texts) != 0 {
				t.Errorf("embedder called %d times, want none", len(embedder.texts))
			}
		})
	}
}

func TestSearchGroupsImagesPerSectionInOneCall(t *testing.T) {
	fake := fakeWithHits(
		domain.SectionHit{Key: "passwords", Score: 0.03},
		domain.SectionHit{Key: "actionlog", Score: 0.02},
		domain.SectionHit{Key: "access", Score: 0.01},
	)

	got, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, &fakeLLM{}, &fakePasswords{}).
		SearchSections(context.Background(), "пароль", searchSettings)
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

	if len(fake.requestedIDs) != 1 || len(fake.requestedIDs[0]) != 3 {
		t.Errorf("image requests = %v, want one request for three sections", fake.requestedIDs)
	}
}

func TestSearchWithoutHitsReadsNothing(t *testing.T) {
	fake := fakeWithHits()

	got, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, &fakeLLM{}, &fakePasswords{}).
		SearchSections(context.Background(), "не существующий запрос", searchSettings)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if len(got) != 0 {
		t.Errorf("sections = %d, want none", len(got))
	}

	if len(fake.requestedIDs) != 0 {
		t.Errorf("images requested %d times, want none", len(fake.requestedIDs))
	}
}

func TestSearchPropagatesErrors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fakePostgres)
	}{
		{name: "search fails", setup: func(f *fakePostgres) { f.searchErr = errAdapter }},
		{name: "sections read fails", setup: func(f *fakePostgres) { f.sectionsErr = errAdapter }},
		{name: "images read fails", setup: func(f *fakePostgres) { f.imagesErr = errAdapter }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fakeWithHits(domain.SectionHit{Key: "passwords", Score: 0.01639})
			tt.setup(fake)

			_, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, &fakeLLM{}, &fakePasswords{}).
				SearchSections(context.Background(), "пароль", searchSettings)
			if !errors.Is(err, errAdapter) {
				t.Errorf("error = %v, want wrapped adapter failure", err)
			}
		})
	}
}
