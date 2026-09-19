#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
service="${POSTGRES_SERVICE:-postgres}"
compose_dir="${POSTGRES_COMPOSE_DIR:-.}"
user="${POSTGRES_SUPERUSER:-postgres}"
password="${POSTGRES_SUPERPASSWORD:-postgres}"
database="${POSTGRES_DB_NAME:-medialog}"

psql() {
	docker compose --project-directory "$compose_dir" exec -T -e PGPASSWORD="$password" "$service" psql -qAt -U "$user" -d "$database" "$@"
}

keys="$(paste -sd, - < "$here/keys.txt" | sed "s/[^,]*/'&'/g")"

missing="$(psql -c "select k from unnest(array[$keys]) k where not exists (select 1 from sections s where s.section_key = k)")"
if [ -n "$missing" ]; then
	echo "нет таких разделов в базе:" >&2
	echo "$missing" >&2
	exit 1
fi

docker compose --project-directory "$compose_dir" exec -T -e PGPASSWORD="$password" "$service" \
	pg_dump -U "$user" -d "$database" --schema-only --no-owner \
	> "$here/schema.sql"

psql -c "\copy (
	select id, section_key, title, breadcrumbs, markdown, source_path, chm_link, version, content_hash, updated_at
	from sections
	where section_key = any(array[$keys])
	order by id) to stdout" > "$here/sections.tsv"

psql -c "\copy (
	select c.id, c.section_id, c.ordinal, c.text, c.embedding, c.text_hash, c.model
	from chunks c
	join sections s on s.id = c.section_id
	where s.section_key = any(array[$keys])
	order by c.id) to stdout" > "$here/chunks.tsv"

psql -c "\copy (
	select i.id, i.section_id, i.image_key, i.stored_path, i.caption, i.ordinal
	from images i
	join sections s on s.id = i.section_id
	where s.section_key = any(array[$keys])
	order by i.id) to stdout" > "$here/images.tsv"

wc -l "$here"/*.tsv
