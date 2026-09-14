CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE sections (
    id           BIGSERIAL PRIMARY KEY,
    section_key  TEXT        NOT NULL UNIQUE,
    title        TEXT        NOT NULL,
    breadcrumbs  TEXT[]      NOT NULL DEFAULT '{}',
    markdown     TEXT        NOT NULL,
    source_path  TEXT        NOT NULL,
    chm_link     TEXT,
    version      TEXT        NOT NULL,
    content_hash TEXT        NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE chunks (
    id         BIGSERIAL PRIMARY KEY,
    section_id BIGINT   NOT NULL REFERENCES sections (id) ON DELETE CASCADE,
    ordinal    INTEGER  NOT NULL,
    text       TEXT     NOT NULL,
    embedding  vector(1024),
    tsv        tsvector GENERATED ALWAYS AS (to_tsvector('russian', text)) STORED,
    UNIQUE (section_id, ordinal)
);

CREATE TABLE images (
    id          BIGSERIAL PRIMARY KEY,
    section_id  BIGINT  NOT NULL REFERENCES sections (id) ON DELETE CASCADE,
    image_key   TEXT    NOT NULL UNIQUE,
    stored_path TEXT    NOT NULL,
    caption     TEXT,
    ordinal     INTEGER NOT NULL
);

CREATE INDEX chunks_embedding_hnsw_idx ON chunks USING hnsw (embedding vector_cosine_ops);
CREATE INDEX chunks_tsv_gin_idx ON chunks USING gin (tsv);
CREATE INDEX chunks_section_id_idx ON chunks (section_id);
CREATE INDEX images_section_id_idx ON images (section_id);
CREATE INDEX sections_breadcrumbs_gin_idx ON sections USING gin (breadcrumbs);
