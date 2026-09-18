ALTER TABLE chunks ADD COLUMN text_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE chunks ALTER COLUMN text_hash DROP DEFAULT;

CREATE INDEX chunks_text_hash_idx ON chunks (text_hash);
