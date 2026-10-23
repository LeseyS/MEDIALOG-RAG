package main

import (
	"strings"
	"testing"
	"time"
)

const sampleLine = `{"task_id":101,"project_id":7,"url":"https://example.planfix.ru/task/101",` +
	`"title":"Slot export","original_title":"Optimise slots","summary":"The query was rewritten.",` +
	`"keywords":["SQL","slots"],"status":"done","created_at":"2022-03-01T10:00:00Z",` +
	`"last_activity_at":"2022-03-05T09:31:13Z","comments_count":3,"linked_tasks":["99",100],` +
	`"embed_text":"Slot export\nThe query was rewritten.","model":"gemma4:e4b",` +
	`"source_hash":"abc","processed_at":"2026-10-22T05:37:50.39857Z"}`

func TestDecodeTasksMapsEveryField(t *testing.T) {
	tasks, err := decodeTasks(strings.NewReader(sampleLine + "\n\n"))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("tasks = %d, want 1 with the blank line skipped", len(tasks))
	}

	task := tasks[0]

	if task.TaskID != 101 || task.ProjectID != 7 || task.URL != "https://example.planfix.ru/task/101" {
		t.Errorf("identity = %d/%d/%s", task.TaskID, task.ProjectID, task.URL)
	}

	if task.Title != "Slot export" || task.OriginalTitle != "Optimise slots" || task.Summary != "The query was rewritten." {
		t.Errorf("texts = %q / %q / %q", task.Title, task.OriginalTitle, task.Summary)
	}

	if strings.Join(task.Keywords, ",") != "SQL,slots" || task.Status != "done" || task.CommentsCount != 3 {
		t.Errorf("keywords, status, comments = %q, %q, %d", task.Keywords, task.Status, task.CommentsCount)
	}

	if len(task.LinkedTasks) != 2 || task.LinkedTasks[0] != 99 || task.LinkedTasks[1] != 100 {
		t.Errorf("linked tasks = %v, want both quoted and bare numbers parsed", task.LinkedTasks)
	}

	if !task.CreatedAt.Equal(time.Date(2022, 3, 1, 10, 0, 0, 0, time.UTC)) || task.LastActivityAt.IsZero() || task.ProcessedAt.IsZero() {
		t.Errorf("times = %v / %v / %v", task.CreatedAt, task.LastActivityAt, task.ProcessedAt)
	}

	if task.EmbedText != "Slot export\nThe query was rewritten." || task.SummaryModel != "gemma4:e4b" || task.SourceHash != "abc" {
		t.Errorf("embed text, model, hash = %q, %q, %q", task.EmbedText, task.SummaryModel, task.SourceHash)
	}
}

func TestDecodeTasksLeavesMissingLastActivityZero(t *testing.T) {
	line := strings.Replace(sampleLine, `"last_activity_at":"2022-03-05T09:31:13Z",`, "", 1)

	tasks, err := decodeTasks(strings.NewReader(line))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if !tasks[0].LastActivityAt.IsZero() {
		t.Errorf("last activity = %v, want zero", tasks[0].LastActivityAt)
	}
}

func TestDecodeTasksRejectsBrokenInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "malformed json on the second line", input: sampleLine + "\n{\"task_id\":", want: "line 2"},
		{name: "unknown field", input: strings.Replace(sampleLine, `"status"`, `"state"`, 1), want: "unknown field"},
		{name: "linked task is not a number", input: strings.Replace(sampleLine, `"99"`, `"abc"`, 1), want: "line 1"},
		{name: "linked task is not an integer", input: strings.Replace(sampleLine, `"99"`, `"1.5"`, 1), want: "linked task"},
		{name: "empty file", input: "\n", want: "no tasks"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeTasks(strings.NewReader(tt.input))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}
