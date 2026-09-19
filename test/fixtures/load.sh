#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
service="${POSTGRES_SERVICE:-postgres}"
compose_dir="${POSTGRES_COMPOSE_DIR:-.}"
user="${POSTGRES_SUPERUSER:-postgres}"
password="${POSTGRES_SUPERPASSWORD:-postgres}"
database="${1:-medialog_test}"

run() {
	docker compose --project-directory "$compose_dir" exec -T -e PGPASSWORD="$password" "$service" psql -qAt -U "$user" -d "$@"
}

docker compose --project-directory "$compose_dir" exec -T -e PGPASSWORD="$password" "$service" \
	psql -qAt -U "$user" -d postgres -c "drop database if exists $database" -c "create database $database"

run "$database" -c "do \$\$ begin
	if not exists (select 1 from pg_roles where rolname = 'medialog_prep') then create role medialog_prep login; end if;
	if not exists (select 1 from pg_roles where rolname = 'medialog_rt') then create role medialog_rt login; end if;
end \$\$"

run "$database" -f - < "$here/schema.sql"
run "$database" -c "truncate sections, chunks, images, queries restart identity cascade"
run "$database" -c "\copy sections (id, section_key, title, breadcrumbs, markdown, source_path, chm_link, version, content_hash, updated_at) from stdin" < "$here/sections.tsv"
run "$database" -c "\copy chunks (id, section_id, ordinal, text, embedding, text_hash, model) from stdin" < "$here/chunks.tsv"
run "$database" -c "\copy images (id, section_id, image_key, stored_path, caption, ordinal) from stdin" < "$here/images.tsv"
run "$database" -c "select setval('sections_id_seq', (select max(id) from sections)), setval('chunks_id_seq', (select max(id) from chunks)), setval('images_id_seq', (select max(id) from images))"
run "$database" -c "select count(*) || ' sections, ' || (select count(*) from chunks) || ' chunks, ' || (select count(*) from images) || ' images' from sections"
