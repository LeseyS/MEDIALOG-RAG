DROP TABLE feedback;

DROP INDEX queries_user_id_idx;

ALTER TABLE queries DROP COLUMN answer;
ALTER TABLE queries DROP COLUMN user_id;

DROP TABLE sessions;
DROP TABLE users;
