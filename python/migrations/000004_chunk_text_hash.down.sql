DROP INDEX chunks_text_hash_idx;

ALTER TABLE chunks DROP COLUMN text_hash;
