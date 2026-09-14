ALTER TABLE chunks ADD COLUMN model TEXT NOT NULL DEFAULT '';
ALTER TABLE chunks ALTER COLUMN model DROP DEFAULT;

DROP INDEX chunks_text_hash_idx;
CREATE INDEX chunks_model_text_hash_idx ON chunks (model, text_hash);
