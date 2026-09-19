package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

var answerSettings = dto.AnswerSettingsIn{
	Search:       searchSettings,
	MaxSections:  3,
	ContextChars: 6000,
	LLMEnabled:   true,
}

func fakeWithSections() *fakePostgres {
	return fakeWithHits(
		domain.ScoredKey{Key: "passwords", Score: 0.03279},
		domain.ScoredKey{Key: "actionlog", Score: 0.01613},
	)
}

func TestAnswerAsksTheModelWithFoundSections(t *testing.T) {
	fake := fakeWithSections()
	llm := &fakeLLM{completion: domain.Completion{
		Text:             "Откройте меню Настройка.",
		Model:            "deepseek/deepseek-v4-flash-0731",
		PromptTokens:     900,
		CompletionTokens: 40,
	}}

	got, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, llm, &fakePasswords{}).
		Answer(context.Background(), "как настроить пароли", answerSettings)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if got.Answer != "Откройте меню Настройка." {
		t.Errorf("answer = %q", got.Answer)
	}

	if got.Degraded {
		t.Error("degraded = true, want a normal answer")
	}

	if got.Model != "deepseek/deepseek-v4-flash-0731" || got.PromptTokens != 900 || got.CompletionTokens != 40 {
		t.Errorf("usage = %q %d %d", got.Model, got.PromptTokens, got.CompletionTokens)
	}

	if len(got.Sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(got.Sections))
	}

	if llm.calls != 1 {
		t.Fatalf("llm calls = %d, want 1", llm.calls)
	}

	if !strings.Contains(llm.user, "как настроить пароли") {
		t.Error("the question is missing from the prompt")
	}

	for _, want := range []string{"Настройка паролей", "текст раздела passwords", "ms-its:MEDIALOG.chm::/passwords.htm"} {
		if !strings.Contains(llm.user, want) {
			t.Errorf("the prompt is missing %q", want)
		}
	}

	if !strings.Contains(llm.system, "МЕДИАЛОГ") {
		t.Error("the system prompt is empty")
	}
}

func TestAnswerKeepsSearchOrderAndLimitsSections(t *testing.T) {
	fake := fakeWithHits(
		domain.ScoredKey{Key: "access", Score: 0.03279},
		domain.ScoredKey{Key: "passwords", Score: 0.01613},
		domain.ScoredKey{Key: "actionlog", Score: 0.01471},
	)

	settings := answerSettings
	settings.MaxSections = 2

	got, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, &fakeLLM{}, &fakePasswords{}).
		Answer(context.Background(), "права доступа", settings)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if len(got.Sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(got.Sections))
	}

	if got.Sections[0].Key != "access" || got.Sections[1].Key != "passwords" {
		t.Errorf("sections = %q, %q", got.Sections[0].Key, got.Sections[1].Key)
	}
}

func TestAnswerDegradesInsteadOfFailing(t *testing.T) {
	tests := []struct {
		name       string
		llm        *fakeLLM
		settings   dto.AnswerSettingsIn
		fake       *fakePostgres
		wantReason string
		wantCalls  int
	}{
		{
			name:       "llm is unavailable",
			llm:        &fakeLLM{err: domain.ErrLLMUnavailable},
			settings:   answerSettings,
			fake:       fakeWithSections(),
			wantReason: domain.ErrLLMUnavailable.Error(),
			wantCalls:  1,
		},
		{
			name: "llm is switched off",
			llm:  &fakeLLM{},
			settings: func() dto.AnswerSettingsIn {
				s := answerSettings
				s.LLMEnabled = false

				return s
			}(),
			fake:       fakeWithSections(),
			wantReason: "llm disabled",
		},
		{
			name:       "search found nothing",
			llm:        &fakeLLM{},
			settings:   answerSettings,
			fake:       fakeWithHits(),
			wantReason: "nothing found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := usecase.New(tt.fake, &fakeEmbedder{vector: []float32{0.1}}, tt.llm, &fakePasswords{}).
				Answer(context.Background(), "как настроить пароли", tt.settings)
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}

			if !got.Degraded {
				t.Error("degraded = false, want true")
			}

			if got.Reason != tt.wantReason {
				t.Errorf("reason = %q, want %q", got.Reason, tt.wantReason)
			}

			if got.Answer != "" {
				t.Errorf("answer = %q, want empty", got.Answer)
			}

			if tt.llm.calls != tt.wantCalls {
				t.Errorf("llm calls = %d, want %d", tt.llm.calls, tt.wantCalls)
			}
		})
	}
}

func TestAnswerWindowsLongSections(t *testing.T) {
	fake := fakeWithHits(domain.ScoredKey{Key: "passwords", Score: 0.03279, ChunkOrdinal: 1})
	fake.sections["passwords"] = domain.Section{
		ID:       7,
		Key:      "passwords",
		Title:    "Настройка паролей",
		Markdown: strings.Repeat("длинный текст раздела. ", 500),
	}
	fake.chunks = map[int][]domain.Chunk{
		7: {
			{ID: 1, SectionID: 7, Ordinal: 0, Text: "первый чанк"},
			{ID: 2, SectionID: 7, Ordinal: 1, Text: "второй чанк про пароли"},
			{ID: 3, SectionID: 7, Ordinal: 2, Text: "третий чанк"},
		},
	}

	llm := &fakeLLM{}

	settings := answerSettings
	settings.ContextChars = 60

	if _, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, llm, &fakePasswords{}).
		Answer(context.Background(), "пароли", settings); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if strings.Contains(llm.user, "длинный текст раздела") {
		t.Error("the whole markdown went into the prompt instead of a window")
	}

	if !strings.Contains(llm.user, "второй чанк про пароли") {
		t.Error("the matched chunk is missing from the prompt")
	}
}

func TestAnswerPropagatesSearchErrors(t *testing.T) {
	fake := fakeWithSections()
	fake.searchErr = errAdapter

	_, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, &fakeLLM{}, &fakePasswords{}).
		Answer(context.Background(), "пароли", answerSettings)

	if !errors.Is(err, errAdapter) {
		t.Errorf("error = %v, want wrapped adapter failure", err)
	}
}

func TestAnswerMarksFiguresInTheContext(t *testing.T) {
	fake := fakeWithHits(domain.ScoredKey{Key: "actionlog", Score: 0.01639})
	fake.sections["actionlog"] = domain.Section{
		ID:    2,
		Key:   "actionlog",
		Title: "Протоколирование действий",
		Markdown: "Нажмите кнопку [Рисунок: log_icon.png] и откройте окно.\n\n" +
			"[Рисунок: log_01.png — Рисунок 10.45. Протоколирование действий]",
	}
	fake.images = map[int][]domain.Image{
		2: {
			{ID: 7526, ImageKey: "log_01.png", Caption: "Рисунок 10.45. Протоколирование действий"},
			{ID: 7527, ImageKey: "log_icon.png"},
		},
	}

	llm := &fakeLLM{}

	if _, err := usecase.New(fake, &fakeEmbedder{vector: []float32{0.1}}, llm, &fakePasswords{}).
		Answer(context.Background(), "протоколирование", answerSettings); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if !strings.Contains(llm.user, "[рисунок 7526: Рисунок 10.45. Протоколирование действий]") {
		t.Errorf("the figure is not marked with its id in the prompt:\n%s", llm.user)
	}

	if !strings.Contains(llm.user, "[Рисунок: log_icon.png]") {
		t.Errorf("the icon must stay as it was:\n%s", llm.user)
	}

	if !strings.Contains(llm.system, "[рисунок") {
		t.Error("the system prompt says nothing about figures")
	}
}
