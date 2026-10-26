package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const searchByVectorSQL = `with candidates as (
    select section_id, ordinal, embedding <=> $1::vector as distance
    from chunks
    where embedding is not null
    order by embedding <=> $1::vector
    limit $2
),
ranked as (
    select section_id, ordinal, row_number() over (order by distance) as rank
    from candidates
),
best as (
    select distinct on (section_id) section_id, ordinal, rank
    from ranked
    order by section_id, rank
)
select s.section_key, 1.0 / ($3::double precision + b.rank), b.ordinal
from best b
join sections s on s.id = b.section_id
order by b.rank
limit $4`

const searchByTextSQL = `with candidates as (
    select c.section_id, c.ordinal, ts_rank_cd(c.tsv, q.query) as relevance
    from chunks c, plainto_tsquery('russian', $1) as q(query)
    where c.tsv @@ q.query
    order by relevance desc
    limit $2
),
ranked as (
    select section_id, ordinal, row_number() over (order by relevance desc) as rank
    from candidates
),
best as (
    select distinct on (section_id) section_id, ordinal, rank
    from ranked
    order by section_id, rank
)
select s.section_key, 1.0 / ($3::double precision + b.rank), b.ordinal
from best b
join sections s on s.id = b.section_id
order by b.rank
limit $4`

func (p *Postgres) SearchSections(ctx context.Context, params domain.SectionSearchParams) ([]domain.SectionHit, error) {
	sql, match := searchByVectorSQL, vectorLiteral(params.Vector)
	if len(params.Vector) == 0 {
		sql, match = searchByTextSQL, params.Query
	}

	rows, err := transaction.TryExtractTX(ctx).Query(ctx, sql, match, params.CandidateLimit, params.RRFConstant, params.TopK)
	if err != nil {
		return nil, fmt.Errorf("search sections: %w", err)
	}

	defer rows.Close()

	var hits []domain.SectionHit

	for rows.Next() {
		var hit domain.SectionHit

		if err := rows.Scan(&hit.Key, &hit.Score, &hit.ChunkOrdinal); err != nil {
			return nil, fmt.Errorf("scan section hit: %w", err)
		}

		hits = append(hits, hit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate section hits: %w", err)
	}

	return hits, nil
}

func (p *Postgres) SectionsByKeys(ctx context.Context, keys []string) ([]domain.Section, error) {
	sql := `select id, section_key, title, breadcrumbs, markdown, source_path, chm_link
		from sections
		where section_key = any($1::text[])`

	rows, err := transaction.TryExtractTX(ctx).Query(ctx, sql, keys)
	if err != nil {
		return nil, fmt.Errorf("query sections by keys: %w", err)
	}

	defer rows.Close()

	var sections []domain.Section

	for rows.Next() {
		var s domain.Section

		if err := rows.Scan(&s.ID, &s.Key, &s.Title, &s.Breadcrumbs, &s.Markdown, &s.SourcePath, &s.ChmLink); err != nil {
			return nil, fmt.Errorf("scan section: %w", err)
		}

		sections = append(sections, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sections: %w", err)
	}

	return sections, nil
}

func (p *Postgres) ChunksBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Chunk, error) {
	sql := `select section_id, ordinal, text
		from chunks
		where section_id = any($1::bigint[])
		order by section_id, ordinal`

	rows, err := transaction.TryExtractTX(ctx).Query(ctx, sql, sectionIDs)
	if err != nil {
		return nil, fmt.Errorf("query chunks by section ids: %w", err)
	}

	defer rows.Close()

	chunks := make(map[int][]domain.Chunk, len(sectionIDs))

	for rows.Next() {
		var chunk domain.Chunk

		if err := rows.Scan(&chunk.SectionID, &chunk.Ordinal, &chunk.Text); err != nil {
			return nil, fmt.Errorf("scan chunk: %w", err)
		}

		chunks[chunk.SectionID] = append(chunks[chunk.SectionID], chunk)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chunks: %w", err)
	}

	return chunks, nil
}

func (p *Postgres) ImagesBySectionIDs(ctx context.Context, sectionIDs []int) (map[int][]domain.Image, error) {
	sql := `select section_id, id, image_key, caption
		from images
		where section_id = any($1::bigint[])
		order by section_id, ordinal`

	rows, err := transaction.TryExtractTX(ctx).Query(ctx, sql, sectionIDs)
	if err != nil {
		return nil, fmt.Errorf("query images by section ids: %w", err)
	}

	defer rows.Close()

	images := make(map[int][]domain.Image, len(sectionIDs))

	for rows.Next() {
		var (
			sectionID int
			image     domain.Image
		)

		if err := rows.Scan(&sectionID, &image.ID, &image.ImageKey, &image.Caption); err != nil {
			return nil, fmt.Errorf("scan image: %w", err)
		}

		images[sectionID] = append(images[sectionID], image)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate images: %w", err)
	}

	return images, nil
}

func (p *Postgres) ImageByID(ctx context.Context, id int) (domain.Image, error) {
	sql := `select id, image_key, caption from images where id = $1`

	var image domain.Image

	err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, id).Scan(&image.ID, &image.ImageKey, &image.Caption)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Image{}, fmt.Errorf("image %d: %w", id, domain.ErrNotFound)
		}

		return domain.Image{}, fmt.Errorf("query image by id: %w", err)
	}

	return image, nil
}
