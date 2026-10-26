package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	PlanfixSummaryOrdinal = 0

	planfixTitleMaxRunes = 200
	sentenceEndings      = ".!?…»\")"
)

type PlanfixTask struct {
	TaskID         int
	ProjectID      int
	URL            string
	Title          string
	OriginalTitle  string
	Summary        string
	Keywords       []string
	Status         string
	CreatedAt      time.Time
	LastActivityAt time.Time
	CommentsCount  int
	LinkedTasks    []int
	EmbedText      string
	SummaryModel   string
	SourceHash     string
	ProcessedAt    time.Time
}

type PlanfixSearchParams struct {
	Vector   []float32
	Limit    int
	MinScore float64
}

type ScoredPlanfixTask struct {
	Task  PlanfixTask
	Score float64
}

type PlanfixChunk struct {
	TaskID    int
	Ordinal   int
	Text      string
	TextHash  string
	Model     string
	Embedding []float32
}

func (t PlanfixTask) Validate() error {
	switch {
	case t.TaskID <= 0:
		return fmt.Errorf("task id %d is not positive: %w", t.TaskID, ErrInvalidPlanfixTask)
	case strings.TrimSpace(t.Title) == "":
		return fmt.Errorf("task %d has no title: %w", t.TaskID, ErrInvalidPlanfixTask)
	case strings.TrimSpace(t.EmbedText) == "":
		return fmt.Errorf("task %d has no embed text: %w", t.TaskID, ErrInvalidPlanfixTask)
	case t.URL == "":
		return fmt.Errorf("task %d has no url: %w", t.TaskID, ErrInvalidPlanfixTask)
	case t.CreatedAt.IsZero():
		return fmt.Errorf("task %d has no creation time: %w", t.TaskID, ErrInvalidPlanfixTask)
	case t.SummaryModel == "" || t.SourceHash == "" || t.ProcessedAt.IsZero():
		return fmt.Errorf("task %d has no processing provenance: %w", t.TaskID, ErrInvalidPlanfixTask)
	}

	return nil
}

func (t PlanfixTask) Problems() []string {
	var problems []string

	summary := strings.TrimSpace(t.Summary)

	if summary == "" {
		problems = append(problems, "summary is empty")
	} else if last, _ := utf8.DecodeLastRuneInString(summary); !strings.ContainsRune(sentenceEndings, last) {
		problems = append(problems, "summary ends mid-sentence")
	}

	if utf8.RuneCountInString(t.Title) > planfixTitleMaxRunes {
		problems = append(problems, fmt.Sprintf("title is longer than %d characters", planfixTitleMaxRunes))
	}

	return problems
}
