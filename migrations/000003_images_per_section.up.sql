ALTER TABLE images DROP CONSTRAINT images_image_key_key;

ALTER TABLE images ADD CONSTRAINT images_section_id_image_key_key UNIQUE (section_id, image_key);

CREATE INDEX images_image_key_idx ON images (image_key);
