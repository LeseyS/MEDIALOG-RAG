CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    disabled_at   TIMESTAMPTZ
);

CREATE TABLE sessions (
    token_hash TEXT        PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

ALTER TABLE queries ADD COLUMN user_id BIGINT REFERENCES users (id) ON DELETE SET NULL;
ALTER TABLE queries ADD COLUMN answer TEXT;

CREATE INDEX queries_user_id_idx ON queries (user_id, id DESC);

CREATE TABLE feedback (
    query_id   BIGINT      PRIMARY KEY REFERENCES queries (id) ON DELETE CASCADE,
    user_id    BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    helpful    BOOLEAN     NOT NULL,
    comment    TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX feedback_helpful_idx ON feedback (helpful);

GRANT SELECT, INSERT ON users TO medialog_rt;
GRANT SELECT, INSERT, DELETE ON sessions TO medialog_rt;
GRANT SELECT, INSERT, UPDATE, DELETE ON feedback TO medialog_rt;
GRANT UPDATE (user_id, answer) ON queries TO medialog_rt;
GRANT USAGE, SELECT ON SEQUENCE users_id_seq TO medialog_rt;

GRANT SELECT, INSERT, UPDATE, DELETE ON users, sessions, feedback TO medialog_prep;
