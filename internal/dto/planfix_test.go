package dto_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func TestNewTaskSearchResponse(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	active := created.Add(48 * time.Hour)

	tests := []struct {
		name     string
		out      dto.TaskSearchOut
		contains []string
		absent   []string
	}{
		{
			name:     "no hits give an empty array, not null",
			out:      dto.TaskSearchOut{},
			contains: []string{`"tasks":[]`, `"degraded":false`},
			absent:   []string{`"reason"`, `"query_id"`},
		},
		{
			name: "unknown last activity is omitted and nil keywords become an empty array",
			out: dto.TaskSearchOut{Tasks: []dto.TaskHitOut{
				{TaskID: 1, Title: "probe", URL: "https://example.planfix.ru/task/1", CreatedAt: created, Score: 0.5},
			}},
			contains: []string{`"task_id":1`, `"keywords":[]`, `"score":0.5`},
			absent:   []string{`"last_activity_at"`},
		},
		{
			name: "known last activity is present",
			out: dto.TaskSearchOut{Tasks: []dto.TaskHitOut{
				{TaskID: 2, Title: "probe", CreatedAt: created, LastActivityAt: active, Keywords: []string{"sms"}},
			}},
			contains: []string{`"last_activity_at":"2026-01-04T03:04:05Z"`, `"keywords":["sms"]`},
		},
		{
			name:     "degraded search carries the reason",
			out:      dto.TaskSearchOut{Degraded: true, Reason: "embedder unavailable"},
			contains: []string{`"degraded":true`, `"reason":"embedder unavailable"`, `"tasks":[]`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(dto.NewTaskSearchResponse(tt.out))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			body := string(raw)

			for _, want := range tt.contains {
				if !strings.Contains(body, want) {
					t.Errorf("body %s does not contain %s", body, want)
				}
			}

			for _, unwanted := range tt.absent {
				if strings.Contains(body, unwanted) {
					t.Errorf("body %s must not contain %s", body, unwanted)
				}
			}
		})
	}
}
