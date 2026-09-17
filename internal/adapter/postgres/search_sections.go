package postgres

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

func (p *Postgres) SearchSections(ctx context.Context, params domain.SearchParams) ([]domain.ScoredKey, error) {
	statement := searchSectionsHybridSQL
	args := []any{
		vectorLiteral(params.Vector),
		params.Query,
		params.CandidateLimit,
		params.RRFConstant,
		params.TopK,
	}

	if len(params.Vector) == 0 {
		statement = searchSectionsFTSSQL
		args = []any{
			params.Query,
			params.CandidateLimit,
			params.RRFConstant,
			params.TopK,
		}
	}

	txOrPool := transaction.TryExtractTX(ctx)

	rows, err := txOrPool.Query(ctx, statement, args...)
	if err != nil {
		return nil, fmt.Errorf("search sections: %w", err)
	}

	defer rows.Close()

	var keys []domain.ScoredKey

	for rows.Next() {
		var key domain.ScoredKey

		if err := rows.Scan(&key.Key, &key.Score); err != nil {
			return nil, fmt.Errorf("scan scored key: %w", err)
		}

		keys = append(keys, key)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scored keys: %w", err)
	}

	return keys, nil
}

func vectorLiteral(vector []float32) string {
	var builder strings.Builder

	builder.Grow(len(vector)*12 + 2)
	builder.WriteByte('[')

	for i, value := range vector {
		if i > 0 {
			builder.WriteByte(',')
		}

		builder.WriteString(strconv.FormatFloat(float64(value), 'f', -1, 32))
	}

	builder.WriteByte(']')

	return builder.String()
}

const searchSectionsHybridSQL = `with vec_top as (
    select section_id, embedding <=> $1::vector as distance
    from chunks
    where embedding is not null
    order by embedding <=> $1::vector
    limit $3
),
vec as (
    select section_id, min(rank) as rank
    from (select section_id, row_number() over (order by distance) as rank from vec_top) r
    group by section_id
),
fts_top as (
    select c.section_id, ts_rank_cd(c.tsv, q.query) as relevance
    from chunks c, plainto_tsquery('russian', $2) as q(query)
    where c.tsv @@ q.query
    order by ts_rank_cd(c.tsv, q.query) desc
    limit $3
),
fts as (
    select section_id, min(rank) as rank
    from (select section_id, row_number() over (order by relevance desc) as rank from fts_top) r
    group by section_id
),
fused as (
    select section_id, sum(1.0 / ($4 + rank))::double precision as score
    from (select section_id, rank from vec union all select section_id, rank from fts) u
    group by section_id
)
select s.section_key, f.score
from fused f
join sections s on s.id = f.section_id
order by f.score desc, s.section_key
limit $5`

const searchSectionsFTSSQL = `with fts_top as (
    select c.section_id, ts_rank_cd(c.tsv, q.query) as relevance
    from chunks c, plainto_tsquery('russian', $1) as q(query)
    where c.tsv @@ q.query
    order by ts_rank_cd(c.tsv, q.query) desc
    limit $2
),
fts as (
    select section_id, min(rank) as rank
    from (select section_id, row_number() over (order by relevance desc) as rank from fts_top) r
    group by section_id
),
fused as (
    select section_id, sum(1.0 / ($3 + rank))::double precision as score
    from fts
    group by section_id
)
select s.section_key, f.score
from fused f
join sections s on s.id = f.section_id
order by f.score desc, s.section_key
limit $4`
