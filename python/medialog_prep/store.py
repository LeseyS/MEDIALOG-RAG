from __future__ import annotations

import hashlib
import os
from dataclasses import dataclass, field
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Iterable, Sequence

    from psycopg import Connection

    from medialog_prep.chunking import Chunk
    from medialog_prep.images import ImageRecord
    from medialog_prep.sections import Section

DEFAULT_DSN = "postgres://medialog_prep:prep@localhost:5432/medialog"


def dsn() -> str:
    return os.environ.get("MEDIALOG_DATABASE_URL", DEFAULT_DSN)


def text_hash(text: str) -> str:
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def as_vector(values: Sequence[float]) -> str:
    return "[" + ",".join(repr(float(value)) for value in values) + "]"


@dataclass
class Stats:
    sections_written: int = 0
    sections_unchanged: int = 0
    chunks_written: int = 0
    images_written: int = 0
    embeddings_computed: int = 0
    embeddings_reused: int = 0
    missing_sections: tuple[str, ...] = field(default=())

    def render(self) -> str:
        return "\n".join(
            [
                f"разделов записано     {self.sections_written}",
                f"разделов без изменений {self.sections_unchanged}",
                f"чанков записано       {self.chunks_written}",
                f"картинок записано     {self.images_written}",
                f"эмбеддингов посчитано {self.embeddings_computed}",
                f"эмбеддингов из кэша   {self.embeddings_reused}",
            ]
        )


def connect(url: str | None = None) -> Connection:
    import psycopg

    return psycopg.connect(url or dsn())


def load_embedding_cache(conn: Connection, model: str) -> dict[str, str]:
    with conn.cursor() as cur:
        cur.execute(
            """
            SELECT text_hash, embedding::text FROM chunks
            WHERE embedding IS NOT NULL AND model = %s
            """,
            (model,),
        )

        return {row[0]: row[1] for row in cur.fetchall()}


def existing_hashes(conn: Connection) -> dict[str, str]:
    with conn.cursor() as cur:
        cur.execute("SELECT section_key, content_hash FROM sections")

        return dict(cur.fetchall())


def upsert_section(conn: Connection, section: Section) -> int:
    with conn.cursor() as cur:
        cur.execute(
            """
            INSERT INTO sections (section_key, title, breadcrumbs, markdown,
                                  source_path, chm_link, version, content_hash, updated_at)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, now())
            ON CONFLICT (section_key) DO UPDATE SET
                title = EXCLUDED.title,
                breadcrumbs = EXCLUDED.breadcrumbs,
                markdown = EXCLUDED.markdown,
                source_path = EXCLUDED.source_path,
                chm_link = EXCLUDED.chm_link,
                version = EXCLUDED.version,
                content_hash = EXCLUDED.content_hash,
                updated_at = now()
            RETURNING id
            """,
            (
                section.key,
                section.title,
                list(section.breadcrumbs),
                section.markdown,
                section.source_path,
                section.chm_link,
                section.version,
                section.content_hash,
            ),
        )
        row = cur.fetchone()

    if row is None:
        message = f"upsert returned no id for section {section.key}"
        raise RuntimeError(message)

    return int(row[0])


def replace_chunks(
    conn: Connection, section_id: int, model: str, chunks: Iterable[tuple[Chunk, str]]
) -> int:
    rows = [
        (section_id, chunk.ordinal, chunk.text, text_hash(chunk.text), vector, model)
        for chunk, vector in chunks
    ]

    with conn.cursor() as cur:
        cur.execute("DELETE FROM chunks WHERE section_id = %s", (section_id,))
        if rows:
            cur.executemany(
                """
                INSERT INTO chunks (section_id, ordinal, text, text_hash, embedding, model)
                VALUES (%s, %s, %s, %s, %s::vector, %s)
                """,
                rows,
            )

    return len(rows)


def replace_images(conn: Connection, section_id: int, records: Iterable[ImageRecord]) -> int:
    rows = [
        (section_id, record.image_key, record.stored_path, record.caption, record.ordinal)
        for record in records
    ]

    with conn.cursor() as cur:
        cur.execute("DELETE FROM images WHERE section_id = %s", (section_id,))
        if rows:
            cur.executemany(
                """
                INSERT INTO images (section_id, image_key, stored_path, caption, ordinal)
                VALUES (%s, %s, %s, %s, %s)
                """,
                rows,
            )

    return len(rows)
