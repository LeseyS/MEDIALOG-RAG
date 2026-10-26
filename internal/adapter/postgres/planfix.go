package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) PlanfixChunkHashes(ctx context.Context, taskIDs []int, model string) (map[int]string, error) {
	sql := `select task_id, text_hash
		from planfix.task_chunks
		where task_id = any($1) and ordinal = $2 and model = $3 and embedding is not null`

	rows, err := transaction.TryExtractTX(ctx).Query(ctx, sql, taskIDs, domain.PlanfixSummaryOrdinal, model)
	if err != nil {
		return nil, fmt.Errorf("query planfix chunk hashes: %w", err)
	}

	defer rows.Close()

	hashes := make(map[int]string, len(taskIDs))

	for rows.Next() {
		var (
			taskID int
			hash   string
		)

		if err := rows.Scan(&taskID, &hash); err != nil {
			return nil, fmt.Errorf("scan planfix chunk hash: %w", err)
		}

		hashes[taskID] = hash
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate planfix chunk hashes: %w", err)
	}

	return hashes, nil
}

func (p *Postgres) SavePlanfixTask(ctx context.Context, task domain.PlanfixTask) error {
	sql := `insert into planfix.tasks
		(task_id, project_id, url, title, original_title, summary, keywords, status,
		 created_at, last_activity_at, comments_count, linked_tasks, summary_model, source_hash, processed_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		on conflict (task_id) do update
		set project_id = excluded.project_id,
		    url = excluded.url,
		    title = excluded.title,
		    original_title = excluded.original_title,
		    summary = excluded.summary,
		    keywords = excluded.keywords,
		    status = excluded.status,
		    created_at = excluded.created_at,
		    last_activity_at = excluded.last_activity_at,
		    comments_count = excluded.comments_count,
		    linked_tasks = excluded.linked_tasks,
		    summary_model = excluded.summary_model,
		    source_hash = excluded.source_hash,
		    processed_at = excluded.processed_at,
		    loaded_at = now()`

	_, err := transaction.TryExtractTX(ctx).Exec(ctx, sql,
		task.TaskID,
		task.ProjectID,
		task.URL,
		task.Title,
		task.OriginalTitle,
		task.Summary,
		nonNil(task.Keywords),
		task.Status,
		task.CreatedAt,
		nullableTime(task.LastActivityAt),
		task.CommentsCount,
		nonNil(task.LinkedTasks),
		task.SummaryModel,
		task.SourceHash,
		task.ProcessedAt,
	)
	if err != nil {
		return fmt.Errorf("save planfix task %d: %w", task.TaskID, err)
	}

	return nil
}

func (p *Postgres) SavePlanfixChunk(ctx context.Context, chunk domain.PlanfixChunk) error {
	sql := `insert into planfix.task_chunks (task_id, ordinal, text, embedding, text_hash, model)
		values ($1, $2, $3, $4::vector, $5, $6)
		on conflict (task_id, ordinal) do update
		set text = excluded.text,
		    embedding = excluded.embedding,
		    text_hash = excluded.text_hash,
		    model = excluded.model`

	_, err := transaction.TryExtractTX(ctx).Exec(ctx, sql,
		chunk.TaskID,
		chunk.Ordinal,
		chunk.Text,
		vectorLiteral(chunk.Embedding),
		chunk.TextHash,
		chunk.Model,
	)
	if err != nil {
		return fmt.Errorf("save planfix chunk %d/%d: %w", chunk.TaskID, chunk.Ordinal, err)
	}

	return nil
}

func (p *Postgres) SearchPlanfixTasks(ctx context.Context, params domain.PlanfixSearchParams) ([]domain.ScoredPlanfixTask, error) {
	rows, err := transaction.TryExtractTX(ctx).Query(ctx, searchPlanfixTasksSQL,
		vectorLiteral(params.Vector),
		params.Limit,
		params.MinScore,
	)
	if err != nil {
		return nil, fmt.Errorf("search planfix tasks: %w", err)
	}

	defer rows.Close()

	var found []domain.ScoredPlanfixTask

	for rows.Next() {
		var (
			hit          domain.ScoredPlanfixTask
			lastActivity *time.Time
		)

		err := rows.Scan(
			&hit.Task.TaskID,
			&hit.Task.URL,
			&hit.Task.Title,
			&hit.Task.Summary,
			&hit.Task.Keywords,
			&hit.Task.Status,
			&hit.Task.CreatedAt,
			&lastActivity,
			&hit.Score,
		)
		if err != nil {
			return nil, fmt.Errorf("scan planfix task: %w", err)
		}

		if lastActivity != nil {
			hit.Task.LastActivityAt = *lastActivity
		}

		found = append(found, hit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate planfix tasks: %w", err)
	}

	return found, nil
}

const searchPlanfixTasksSQL = `with nearest as (
    select task_id, min(embedding <=> $1::vector) as distance
    from planfix.task_chunks
    where embedding is not null
    group by task_id
)
select t.task_id, t.url, t.title, t.summary, t.keywords, t.status,
       t.created_at, t.last_activity_at, 1 - n.distance as score
from nearest n
join planfix.tasks t using (task_id)
where 1 - n.distance >= $3
order by n.distance, t.task_id
limit $2`

func (p *Postgres) InTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, inside := transaction.TryExtractTX(ctx).(*transaction.Transaction); inside {
		return fn(ctx)
	}

	if err := transaction.Wrap(ctx, fn); err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	return nil
}

func nonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}

	return values
}

func nullableTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}

	return value
}
