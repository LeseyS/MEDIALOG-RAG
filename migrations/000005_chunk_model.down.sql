DROP INDEX chunks_model_text_hash_idx;
CREATE INDEX chunks_text_hash_idx ON chunks (text_hash);

ALTER TABLE chunks DROP COLUMN model;
