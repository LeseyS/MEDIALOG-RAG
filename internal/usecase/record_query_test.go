package usecase_test

import (
	"context"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

func TestRecordQueryPassesEveryFieldToStorage(t *testing.T) {
	fake := newFake()

	entry := dto.QueryLogIn{
		Kind:             domain.QueryKindAnswer,
		Query:            "как настроить сетку расписания",
		Sections:         5,
		TopSectionKey:    "planning_making_elements_pl",
		TopScore:         0.01639,
		Degraded:         true,
		Reason:           "llm disabled",
		Model:            "deepseek/deepseek-v4-flash-0731",
		PromptTokens:     4098,
		CompletionTokens: 312,
		TookMS:           1200,
	}

	usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).RecordQuery(context.Background(), entry)

	if len(fake.saved) != 1 {
		t.Fatalf("saved %d entries, want 1", len(fake.saved))
	}

	if got := fake.saved[0]; got != domain.QueryLog(entry) {
		t.Errorf("saved = %+v, want %+v", got, entry)
	}
}

func TestRecordQuerySwallowsStorageFailures(t *testing.T) {
	fake := newFake()
	fake.saveErr = errAdapter

	usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).
		RecordQuery(context.Background(), dto.QueryLogIn{Kind: domain.QueryKindSearch, Query: "пароль"})

	if len(fake.saved) != 1 {
		t.Errorf("storage called %d times, want the attempt to happen", len(fake.saved))
	}
}
