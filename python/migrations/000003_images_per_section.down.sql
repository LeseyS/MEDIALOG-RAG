DROP INDEX images_image_key_idx;

ALTER TABLE images DROP CONSTRAINT images_section_id_image_key_key;

ALTER TABLE images ADD CONSTRAINT images_image_key_key UNIQUE (image_key);
