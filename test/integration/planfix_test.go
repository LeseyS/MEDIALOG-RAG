//go:build integration

package test

import (
	"context"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (s *Suite) TestRuntimeRoleReadsPlanfixButCannotWrite() {
	s.inRolledBackTX(func(ctx context.Context) {
		hashes, err := s.repo.PlanfixChunkHashes(ctx, []int{1}, "probe-model")
		s.NoError(err)
		s.Empty(hashes)

		_, err = transaction.TryExtractTX(ctx).Exec(ctx,
			`insert into planfix.tasks (task_id, project_id, url, title, original_title, summary, status,
			  created_at, summary_model, source_hash, processed_at)
			 values (1, 1, 'probe', 'probe', 'probe', 'probe', 'probe', now(), 'probe', 'probe', now())`)
		s.Error(err)
		s.Contains(err.Error(), "permission denied")
	})
}

func (s *Suite) TestRuntimeRoleCannotSavePlanfixTask() {
	s.inRolledBackTX(func(ctx context.Context) {
		err := s.repo.SavePlanfixTask(ctx, domain.PlanfixTask{TaskID: 1, URL: "probe", Title: "probe"})

		s.Error(err)
		s.Contains(err.Error(), "permission denied")
	})
}

func (s *Suite) TestRuntimeRoleSearchesPlanfixTasks() {
	vector := make([]float32, 1024)
	vector[0] = 1

	tests := []struct {
		name     string
		limit    int
		minScore float64
	}{
		{name: "no threshold keeps the limit", limit: 3, minScore: -1},
		{name: "impossible threshold returns nothing", limit: 3, minScore: 1},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			found, err := s.repo.SearchPlanfixTasks(context.Background(), domain.PlanfixSearchParams{
				Vector:   vector,
				Limit:    tt.limit,
				MinScore: tt.minScore,
			})
			s.Require().NoError(err)
			s.LessOrEqual(len(found), tt.limit)

			for i, hit := range found {
				s.GreaterOrEqual(hit.Score, tt.minScore)
				s.NotEmpty(hit.Task.URL)

				if i > 0 {
					s.LessOrEqual(hit.Score, found[i-1].Score)
				}
			}
		})
	}
}
