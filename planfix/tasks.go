package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

const maxLineBytes = 1 << 20

type taskRecord struct {
	TaskID         int           `json:"task_id"`
	ProjectID      int           `json:"project_id"`
	URL            string        `json:"url"`
	Title          string        `json:"title"`
	OriginalTitle  string        `json:"original_title"`
	Summary        string        `json:"summary"`
	Keywords       []string      `json:"keywords"`
	Status         string        `json:"status"`
	CreatedAt      time.Time     `json:"created_at"`
	LastActivityAt *time.Time    `json:"last_activity_at"`
	CommentsCount  int           `json:"comments_count"`
	LinkedTasks    []json.Number `json:"linked_tasks"`
	EmbedText      string        `json:"embed_text"`
	Model          string        `json:"model"`
	SourceHash     string        `json:"source_hash"`
	ProcessedAt    time.Time     `json:"processed_at"`
}

func readTasks(path string) ([]domain.PlanfixTask, error) {
	file, err := os.Open(path) //nolint:gosec
	if err != nil {
		return nil, fmt.Errorf("open tasks: %w", err)
	}

	defer file.Close() //nolint:errcheck

	return decodeTasks(file)
}

func decodeTasks(input io.Reader) ([]domain.PlanfixTask, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)

	var tasks []domain.PlanfixTask

	for line := 1; scanner.Scan(); line++ {
		raw := bytes.TrimSpace(scanner.Bytes())
		if len(raw) == 0 {
			continue
		}

		var record taskRecord

		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&record); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}

		task, err := record.toDomain()
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}

		tasks = append(tasks, task)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read tasks: %w", err)
	}

	if len(tasks) == 0 {
		return nil, errors.New("no tasks in the file")
	}

	return tasks, nil
}

func (r taskRecord) toDomain() (domain.PlanfixTask, error) {
	linked := make([]int, 0, len(r.LinkedTasks))

	for _, number := range r.LinkedTasks {
		id, err := number.Int64()
		if err != nil {
			return domain.PlanfixTask{}, fmt.Errorf("task %d: linked task %q is not a number", r.TaskID, number)
		}

		linked = append(linked, int(id))
	}

	task := domain.PlanfixTask{
		TaskID:        r.TaskID,
		ProjectID:     r.ProjectID,
		URL:           r.URL,
		Title:         r.Title,
		OriginalTitle: r.OriginalTitle,
		Summary:       r.Summary,
		Keywords:      r.Keywords,
		Status:        r.Status,
		CreatedAt:     r.CreatedAt,
		CommentsCount: r.CommentsCount,
		LinkedTasks:   linked,
		EmbedText:     r.EmbedText,
		SummaryModel:  r.Model,
		SourceHash:    r.SourceHash,
		ProcessedAt:   r.ProcessedAt,
	}

	if r.LastActivityAt != nil {
		task.LastActivityAt = *r.LastActivityAt
	}

	return task, nil
}
