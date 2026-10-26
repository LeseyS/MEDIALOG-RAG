package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

var taskSettings = dto.TaskSearchSettingsIn{TopK: 10, MinScore: 0.45, MaxQueryChars: 2000}

func scoredTask(id int, title string, score float64) domain.ScoredPlanfixTask {
	return domain.ScoredPlanfixTask{
		Task: domain.PlanfixTask{
			TaskID:    id,
			URL:       "https://example.planfix.ru/task/" + title,
			Title:     title,
			Summary:   "summary of " + title,
			Keywords:  []string{title},
			Status:    "done",
			CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		},
		Score: score,
	}
}

func TestSearchTasksReturnsHitsInOrder(t *testing.T) {
	pg := newFake()
	pg.planfix.found = []domain.ScoredPlanfixTask{
		scoredTask(23573, "sms-code", 0.71),
		scoredTask(24247, "attach-form", 0.64),
	}
	embedder := &fakeEmbedder{vector: []float32{0.6, 0.8}}

	out, err := usecase.New(pg, embedder, &fakeLLM{}, &fakePasswords{}).
		SearchTasks(context.Background(), "  sms code is not delivered  ", taskSettings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out.Degraded {
		t.Fatal("search must not be degraded when the embedder answers")
	}

	if len(out.Tasks) != 2 || out.Tasks[0].TaskID != 23573 || out.Tasks[1].TaskID != 24247 {
		t.Fatalf("tasks = %+v, want 23573 then 24247", out.Tasks)
	}

	if out.Tasks[0].Score != 0.71 || out.Tasks[0].URL == "" || out.Tasks[0].Summary == "" {
		t.Fatalf("first hit lost fields: %+v", out.Tasks[0])
	}

	if len(embedder.texts) != 1 || embedder.texts[0] != "sms code is not delivered" {
		t.Fatalf("embedded texts = %q, want the trimmed query once", embedder.texts)
	}

	params := pg.planfix.searchParams
	if len(params) != 1 || params[0].Limit != 10 || params[0].MinScore != 0.45 || len(params[0].Vector) != 2 {
		t.Fatalf("search params = %+v, want limit 10, min score 0.45 and the query vector", params)
	}
}

func TestSearchTasksRejectsBadInput(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		settings dto.TaskSearchSettingsIn
		want     error
	}{
		{name: "empty query", query: "   ", settings: taskSettings, want: domain.ErrEmptyQuery},
		{name: "zero top k", query: "q", settings: dto.TaskSearchSettingsIn{TopK: 0, MinScore: 0.45, MaxQueryChars: 2000}, want: domain.ErrInvalidSearchSettings},
		{name: "min score above one", query: "q", settings: dto.TaskSearchSettingsIn{TopK: 5, MinScore: 1.1, MaxQueryChars: 2000}, want: domain.ErrInvalidSearchSettings},
		{name: "query above the length limit", query: strings.Repeat("я", 2001), settings: taskSettings, want: domain.ErrQueryTooLong},
		{name: "missing length limit", query: "q", settings: dto.TaskSearchSettingsIn{TopK: 5, MinScore: 0.45}, want: domain.ErrInvalidSearchSettings},
		{name: "min score below minus one", query: "q", settings: dto.TaskSearchSettingsIn{TopK: 5, MinScore: -1.1, MaxQueryChars: 2000}, want: domain.ErrInvalidSearchSettings},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pg := newFake()

			_, err := usecase.New(pg, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).
				SearchTasks(context.Background(), tt.query, tt.settings)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}

			if len(pg.planfix.searchParams) != 0 {
				t.Fatal("database must not be queried on invalid input")
			}
		})
	}
}

func TestSearchTasksDegradesWhenEmbedderIsDown(t *testing.T) {
	pg := newFake()

	out, err := usecase.New(pg, &fakeEmbedder{err: errAdapter}, &fakeLLM{}, &fakePasswords{}).
		SearchTasks(context.Background(), "sms code", taskSettings)
	if err != nil {
		t.Fatalf("embedder failure must not be an error, got %v", err)
	}

	if !out.Degraded || out.Reason != domain.ErrEmbedderUnavailable.Error() || len(out.Tasks) != 0 {
		t.Fatalf("out = %+v, want degraded with embedder unavailable and no tasks", out)
	}

	if len(pg.planfix.searchParams) != 0 {
		t.Fatal("database must not be queried without a vector")
	}
}

func TestSearchTasksWrapsDatabaseError(t *testing.T) {
	pg := newFake()
	pg.planfix.searchErr = errAdapter

	_, err := usecase.New(pg, &fakeEmbedder{vector: []float32{1}}, &fakeLLM{}, &fakePasswords{}).
		SearchTasks(context.Background(), "sms code", taskSettings)
	if !errors.Is(err, errAdapter) {
		t.Fatalf("error = %v, want wrapped adapter failure", err)
	}
}
