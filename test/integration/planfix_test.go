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
