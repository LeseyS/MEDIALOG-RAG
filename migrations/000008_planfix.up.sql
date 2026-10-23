CREATE SCHEMA planfix;

CREATE TABLE planfix.tasks (
    task_id          BIGINT      PRIMARY KEY,
    project_id       BIGINT      NOT NULL,
    url              TEXT        NOT NULL,
    title            TEXT        NOT NULL,
    original_title   TEXT        NOT NULL,
    summary          TEXT        NOT NULL,
    keywords         TEXT[]      NOT NULL DEFAULT '{}',
    status           TEXT        NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    last_activity_at TIMESTAMPTZ,
    comments_count   INTEGER     NOT NULL DEFAULT 0,
    linked_tasks     BIGINT[]    NOT NULL DEFAULT '{}',
    summary_model    TEXT        NOT NULL,
    source_hash      TEXT        NOT NULL,
    processed_at     TIMESTAMPTZ NOT NULL,
    loaded_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE planfix.task_chunks (
    id        BIGSERIAL PRIMARY KEY,
    task_id   BIGINT   NOT NULL REFERENCES planfix.tasks (task_id) ON DELETE CASCADE,
    ordinal   INTEGER  NOT NULL,
    text      TEXT     NOT NULL,
    embedding vector(1024),
    tsv       tsvector GENERATED ALWAYS AS (to_tsvector('russian', text)) STORED,
    text_hash TEXT     NOT NULL,
    model     TEXT     NOT NULL,
    UNIQUE (task_id, ordinal)
);

CREATE INDEX tasks_project_id_idx ON planfix.tasks (project_id);
CREATE INDEX task_chunks_tsv_gin_idx ON planfix.task_chunks USING gin (tsv);
CREATE INDEX task_chunks_model_text_hash_idx ON planfix.task_chunks (model, text_hash);

GRANT USAGE ON SCHEMA planfix TO medialog_prep, medialog_rt;

GRANT SELECT, INSERT, UPDATE, DELETE ON planfix.tasks, planfix.task_chunks TO medialog_prep;
GRANT USAGE, SELECT ON SEQUENCE planfix.task_chunks_id_seq TO medialog_prep;

GRANT SELECT ON planfix.tasks, planfix.task_chunks TO medialog_rt;

ALTER DEFAULT PRIVILEGES IN SCHEMA planfix GRANT SELECT ON TABLES TO medialog_rt;
ALTER DEFAULT PRIVILEGES IN SCHEMA planfix GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO medialog_prep;
ALTER DEFAULT PRIVILEGES IN SCHEMA planfix GRANT USAGE, SELECT ON SEQUENCES TO medialog_prep;
