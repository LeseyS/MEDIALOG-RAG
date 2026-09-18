DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'medialog_prep') THEN
        CREATE ROLE medialog_prep LOGIN;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'medialog_rt') THEN
        CREATE ROLE medialog_rt LOGIN;
    END IF;
END
$$;

GRANT USAGE ON SCHEMA public TO medialog_prep, medialog_rt;

GRANT SELECT, INSERT, UPDATE, DELETE ON sections, chunks, images TO medialog_prep;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO medialog_prep;

GRANT SELECT ON sections, chunks, images TO medialog_rt;

ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO medialog_rt;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO medialog_prep;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO medialog_prep;
