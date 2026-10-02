CREATE TABLE queries (
    id                BIGSERIAL PRIMARY KEY,
    kind              TEXT        NOT NULL,
    query             TEXT        NOT NULL,
    sections          INTEGER     NOT NULL DEFAULT 0,
    top_section_key   TEXT,
    top_score         DOUBLE PRECISION,
    degraded          BOOLEAN     NOT NULL DEFAULT FALSE,
    reason            TEXT,
    model             TEXT,
    prompt_tokens     INTEGER     NOT NULL DEFAULT 0,
    completion_tokens INTEGER     NOT NULL DEFAULT 0,
    took_ms           INTEGER     NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX queries_created_at_idx ON queries (created_at DESC);
CREATE INDEX queries_kind_idx ON queries (kind);

GRANT SELECT, INSERT ON queries TO medialog_rt;
GRANT USAGE, SELECT ON SEQUENCE queries_id_seq TO medialog_rt;
GRANT SELECT, INSERT, UPDATE, DELETE ON queries TO medialog_prep;
