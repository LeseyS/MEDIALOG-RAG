package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

func validPlanfixTask() domain.PlanfixTask {
	created := time.Date(2022, 3, 1, 10, 0, 0, 0, time.UTC)

	return domain.PlanfixTask{
		TaskID:       42,
		URL:          "https://example.planfix.ru/task/42",
		Title:        "Slot export optimisation",
		Summary:      "The query was rewritten.",
		EmbedText:    "Slot export optimisation\nThe query was rewritten.",
		CreatedAt:    created,
		SummaryModel: "gemma4:e4b",
		SourceHash:   "abc",
		ProcessedAt:  created,
	}
}

func TestPlanfixTaskValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*domain.PlanfixTask)
		valid  bool
	}{
		{name: "complete task", mutate: func(*domain.PlanfixTask) {}, valid: true},
		{name: "zero id", mutate: func(task *domain.PlanfixTask) { task.TaskID = 0 }},
		{name: "blank title", mutate: func(task *domain.PlanfixTask) { task.Title = "  " }},
		{name: "blank embed text", mutate: func(task *domain.PlanfixTask) { task.EmbedText = "\n" }},
		{name: "no url", mutate: func(task *domain.PlanfixTask) { task.URL = "" }},
		{name: "no creation time", mutate: func(task *domain.PlanfixTask) { task.CreatedAt = time.Time{} }},
		{name: "no summary model", mutate: func(task *domain.PlanfixTask) { task.SummaryModel = "" }},
		{name: "no source hash", mutate: func(task *domain.PlanfixTask) { task.SourceHash = "" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := validPlanfixTask()
			tt.mutate(&task)

			err := task.Validate()

			if tt.valid && err != nil {
				t.Errorf("error = %v, want none", err)
			}

			if !tt.valid && !errors.Is(err, domain.ErrInvalidPlanfixTask) {
				t.Errorf("error = %v, want ErrInvalidPlanfixTask", err)
			}
		})
	}
}

func TestPlanfixTaskProblems(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		summary string
		want    []string
	}{
		{name: "clean task", title: "Short title", summary: "Finished.", want: nil},
		{name: "summary closed by a guillemet", title: "Short title", summary: "Button renamed to «Get code»", want: nil},
		{name: "summary cut mid-sentence", title: "Short title", summary: "The task was about the mechanism", want: []string{"summary ends mid-sentence"}},
		{name: "empty summary", title: "Short title", summary: " ", want: []string{"summary is empty"}},
		{name: "long title counted in characters, not bytes", title: strings.Repeat("é", 150), summary: "Done.", want: nil},
		{
			name:    "whole model output in the title",
			title:   strings.Repeat("é", 201),
			summary: "Done.",
			want:    []string{"title is longer than 200 characters"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := validPlanfixTask()
			task.Title = tt.title
			task.Summary = tt.summary

			got := task.Problems()

			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("problems = %q, want %q", got, tt.want)
			}
		})
	}
}
