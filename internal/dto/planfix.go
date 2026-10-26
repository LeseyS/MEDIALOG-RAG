package dto

import "time"

type PlanfixLoadSettingsIn struct {
	BatchSize int
}

type PlanfixWarning struct {
	TaskID  int
	Problem string
}

type PlanfixLoadOut struct {
	Tasks     int
	Embedded  int
	Unchanged int
	Model     string
	Warnings  []PlanfixWarning
}

type TaskSearchSettingsIn struct {
	TopK          int
	MinScore      float64
	MaxQueryChars int
}

type TaskHitOut struct {
	TaskID         int
	URL            string
	Title          string
	Summary        string
	Keywords       []string
	Status         string
	CreatedAt      time.Time
	LastActivityAt time.Time
	Score          float64
}

type TaskSearchOut struct {
	Tasks    []TaskHitOut
	Degraded bool
	Reason   string
}

type TaskSearchRequest struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k"`
}

type TaskSearchResponse struct {
	QueryID  int            `json:"query_id,omitempty"`
	Degraded bool           `json:"degraded"`
	Reason   string         `json:"reason,omitempty"`
	Tasks    []TaskResponse `json:"tasks"`
}

type TaskResponse struct {
	TaskID         int        `json:"task_id"`
	Title          string     `json:"title"`
	Summary        string     `json:"summary"`
	URL            string     `json:"url"`
	Status         string     `json:"status"`
	Keywords       []string   `json:"keywords"`
	CreatedAt      time.Time  `json:"created_at"`
	LastActivityAt *time.Time `json:"last_activity_at,omitempty"`
	Score          float64    `json:"score"`
}

func NewTaskSearchResponse(out TaskSearchOut) TaskSearchResponse {
	tasks := make([]TaskResponse, 0, len(out.Tasks))

	for _, hit := range out.Tasks {
		task := TaskResponse{
			TaskID:    hit.TaskID,
			Title:     hit.Title,
			Summary:   hit.Summary,
			URL:       hit.URL,
			Status:    hit.Status,
			Keywords:  hit.Keywords,
			CreatedAt: hit.CreatedAt,
			Score:     hit.Score,
		}

		if task.Keywords == nil {
			task.Keywords = []string{}
		}

		if !hit.LastActivityAt.IsZero() {
			lastActivity := hit.LastActivityAt
			task.LastActivityAt = &lastActivity
		}

		tasks = append(tasks, task)
	}

	return TaskSearchResponse{Degraded: out.Degraded, Reason: out.Reason, Tasks: tasks}
}
