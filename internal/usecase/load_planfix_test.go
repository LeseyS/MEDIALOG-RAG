package usecase_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

const embedModel = "deepvk/USER-bge-m3"

func planfixTask(id int, embedText string) domain.PlanfixTask {
	created := time.Date(2022, 3, 1, 10, 0, 0, 0, time.UTC)

	return domain.PlanfixTask{
		TaskID:        id,
		ProjectID:     100,
		URL:           "https://example.planfix.ru/task/" + embedText,
		Title:         "title " + embedText,
		OriginalTitle: "original " + embedText,
		Summary:       "Summary of " + embedText + ".",
		Keywords:      []string{"keyword"},
		Status:        "done",
		CreatedAt:     created,
		EmbedText:     embedText,
		SummaryModel:  "gemma4:e4b",
		SourceHash:    "source-" + embedText,
		ProcessedAt:   created.Add(time.Hour),
	}
}

func sha(text string) string {
	sum := sha256.Sum256([]byte(text))

	return hex.EncodeToString(sum[:])
}

func planfixUseCase(fake *fakePostgres, embedder *fakeEmbedder) *usecase.UseCase {
	return usecase.New(fake, embedder, &fakeLLM{}, &fakePasswords{})
}

func TestLoadPlanfixTasksEmbedsOnlyNewAndChangedTexts(t *testing.T) {
	fake := newFake()
	fake.planfix.hashes = map[int]string{
		1: sha("unchanged"),
		2: sha("old text"),
	}

	embedder := &fakeEmbedder{vector: []float32{0.1, 0.2}, info: domain.EmbedderInfo{Model: embedModel}}

	tasks := []domain.PlanfixTask{
		planfixTask(1, "unchanged"),
		planfixTask(2, "new text"),
		planfixTask(3, "brand new"),
	}

	out, err := planfixUseCase(fake, embedder).LoadPlanfixTasks(context.Background(), tasks, dto.PlanfixLoadSettingsIn{BatchSize: 8})
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if len(embedder.texts) != 2 || embedder.texts[0] != "new text" || embedder.texts[1] != "brand new" {
		t.Errorf("embedded texts = %q, want only the changed and the new one", embedder.texts)
	}

	if fake.planfix.hashesModel != embedModel {
		t.Errorf("stored hashes looked up for model %q, want %q", fake.planfix.hashesModel, embedModel)
	}

	if len(fake.planfix.tasks) != 3 {
		t.Errorf("saved tasks = %d, want every task so that status and dates stay fresh", len(fake.planfix.tasks))
	}

	if len(fake.planfix.chunks) != 2 {
		t.Fatalf("saved chunks = %d, want 2", len(fake.planfix.chunks))
	}

	chunk := fake.planfix.chunks[0]
	if chunk.TaskID != 2 || chunk.Ordinal != domain.PlanfixSummaryOrdinal || chunk.Text != "new text" ||
		chunk.TextHash != sha("new text") || chunk.Model != embedModel || len(chunk.Embedding) != 2 {
		t.Errorf("chunk = %+v, want task 2 with its text, hash, model and vector", chunk)
	}

	want := dto.PlanfixLoadOut{Tasks: 3, Embedded: 2, Unchanged: 1, Model: embedModel}
	if out.Tasks != want.Tasks || out.Embedded != want.Embedded || out.Unchanged != want.Unchanged || out.Model != want.Model {
		t.Errorf("out = %+v, want %+v", out, want)
	}
}

func TestLoadPlanfixTasksSplitsEmbeddingIntoBatches(t *testing.T) {
	fake := newFake()
	embedder := &fakeEmbedder{vector: []float32{1}, info: domain.EmbedderInfo{Model: embedModel}}

	tasks := make([]domain.PlanfixTask, 0, 5)
	for i := 1; i <= 5; i++ {
		tasks = append(tasks, planfixTask(i, "text "+string(rune('a'+i))))
	}

	_, err := planfixUseCase(fake, embedder).LoadPlanfixTasks(context.Background(), tasks, dto.PlanfixLoadSettingsIn{BatchSize: 2})
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if len(embedder.batches) != 3 || embedder.batches[0] != 2 || embedder.batches[1] != 2 || embedder.batches[2] != 1 {
		t.Errorf("batches = %v, want [2 2 1]", embedder.batches)
	}
}

func TestLoadPlanfixTasksSavesEverythingInOneTransaction(t *testing.T) {
	fake := newFake()
	embedder := &fakeEmbedder{vector: []float32{1}, info: domain.EmbedderInfo{Model: embedModel}}

	tasks := []domain.PlanfixTask{planfixTask(1, "a"), planfixTask(2, "b")}

	_, err := planfixUseCase(fake, embedder).LoadPlanfixTasks(context.Background(), tasks, dto.PlanfixLoadSettingsIn{BatchSize: 8})
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if fake.planfix.transactions != 1 {
		t.Errorf("transactions = %d, want 1", fake.planfix.transactions)
	}

	if fake.planfix.outsideSaves != 0 {
		t.Errorf("%d writes happened outside the transaction", fake.planfix.outsideSaves)
	}
}

func TestLoadPlanfixTasksWritesNothingWhenTheEmbedderFails(t *testing.T) {
	tests := []struct {
		name     string
		embedder *fakeEmbedder
	}{
		{
			name:     "embedder is down",
			embedder: &fakeEmbedder{healthErr: domain.ErrEmbedderUnavailable},
		},
		{
			name:     "embedding request fails",
			embedder: &fakeEmbedder{err: errAdapter, info: domain.EmbedderInfo{Model: embedModel}},
		},
		{
			name:     "embedder does not name its model",
			embedder: &fakeEmbedder{vector: []float32{1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()

			_, err := planfixUseCase(fake, tt.embedder).LoadPlanfixTasks(context.Background(),
				[]domain.PlanfixTask{planfixTask(1, "a")}, dto.PlanfixLoadSettingsIn{BatchSize: 8})
			if err == nil {
				t.Fatal("error = nil, want the embedder failure")
			}

			if fake.planfix.transactions != 0 || len(fake.planfix.tasks) != 0 || len(fake.planfix.chunks) != 0 {
				t.Errorf("database was touched: %+v", fake.planfix)
			}
		})
	}
}

func TestLoadPlanfixTasksRejectsBadInput(t *testing.T) {
	broken := planfixTask(2, "b")
	broken.EmbedText = " "

	tests := []struct {
		name     string
		tasks    []domain.PlanfixTask
		settings dto.PlanfixLoadSettingsIn
		want     error
	}{
		{
			name:     "zero batch size",
			tasks:    []domain.PlanfixTask{planfixTask(1, "a")},
			settings: dto.PlanfixLoadSettingsIn{},
			want:     domain.ErrInvalidLoadSettings,
		},
		{
			name:     "same task twice",
			tasks:    []domain.PlanfixTask{planfixTask(1, "a"), planfixTask(1, "b")},
			settings: dto.PlanfixLoadSettingsIn{BatchSize: 8},
			want:     domain.ErrDuplicatePlanfixTask,
		},
		{
			name:     "task without embed text",
			tasks:    []domain.PlanfixTask{planfixTask(1, "a"), broken},
			settings: dto.PlanfixLoadSettingsIn{BatchSize: 8},
			want:     domain.ErrInvalidPlanfixTask,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			embedder := &fakeEmbedder{vector: []float32{1}, info: domain.EmbedderInfo{Model: embedModel}}

			_, err := planfixUseCase(fake, embedder).LoadPlanfixTasks(context.Background(), tt.tasks, tt.settings)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}

			if len(embedder.texts) != 0 || fake.planfix.transactions != 0 {
				t.Error("bad input reached the embedder or the database")
			}
		})
	}
}

func TestLoadPlanfixTasksReportsSuspiciousSummariesButLoadsThem(t *testing.T) {
	fake := newFake()
	embedder := &fakeEmbedder{vector: []float32{1}, info: domain.EmbedderInfo{Model: embedModel}}

	cut := planfixTask(7, "cut")
	cut.Summary = "The task was about the mechanism"

	out, err := planfixUseCase(fake, embedder).LoadPlanfixTasks(context.Background(),
		[]domain.PlanfixTask{planfixTask(1, "fine"), cut}, dto.PlanfixLoadSettingsIn{BatchSize: 8})
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if len(out.Warnings) != 1 || out.Warnings[0].TaskID != 7 {
		t.Errorf("warnings = %+v, want one for task 7", out.Warnings)
	}

	if len(fake.planfix.tasks) != 2 {
		t.Errorf("saved tasks = %d, want the suspicious one saved too", len(fake.planfix.tasks))
	}
}

func TestLoadPlanfixTasksStopsOnSaveError(t *testing.T) {
	fake := newFake()
	fake.planfix.saveErr = errAdapter
	embedder := &fakeEmbedder{vector: []float32{1}, info: domain.EmbedderInfo{Model: embedModel}}

	_, err := planfixUseCase(fake, embedder).LoadPlanfixTasks(context.Background(),
		[]domain.PlanfixTask{planfixTask(1, "a"), planfixTask(2, "b")}, dto.PlanfixLoadSettingsIn{BatchSize: 8})
	if !errors.Is(err, errAdapter) {
		t.Fatalf("error = %v, want the save failure", err)
	}

	if len(fake.planfix.tasks) != 1 {
		t.Errorf("save attempts = %d, want the loop to stop at the first failure", len(fake.planfix.tasks))
	}
}
