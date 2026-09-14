from __future__ import annotations

import sys
import time
from typing import TYPE_CHECKING

from medialog_prep import store
from medialog_prep.chunking import chunk_section
from medialog_prep.images import collect as collect_images

if TYPE_CHECKING:
    from collections.abc import Iterable

    from psycopg import Connection

    from medialog_prep.chunking import Chunk, Config, TokenCounter
    from medialog_prep.embedding import Embedder
    from medialog_prep.sections import Section


def index(
    conn: Connection,
    sections: Iterable[Section],
    embedder: Embedder,
    count: TokenCounter,
    config: Config,
    *,
    force: bool = False,
    progress_every: int = 100,
) -> store.Stats:
    stats = store.Stats()
    cache = store.load_embedding_cache(conn, embedder.model)
    known = store.existing_hashes(conn)
    started = time.monotonic()
    seen = 0

    for section in sections:
        seen += 1
        if progress_every and seen % progress_every == 0:
            _report(seen, stats, time.monotonic() - started)

        if not force and known.get(section.key) == section.content_hash:
            stats.sections_unchanged += 1
            continue

        chunks = chunk_section(section, count, config)
        vectors = _vectors_for(chunks, cache, embedder, stats)

        section_id = store.upsert_section(conn, section)
        paired = zip(chunks, vectors, strict=True)
        stats.chunks_written += store.replace_chunks(conn, section_id, embedder.model, paired)
        stats.images_written += store.replace_images(conn, section_id, collect_images([section]))
        stats.sections_written += 1

        conn.commit()

    if progress_every:
        _report(seen, stats, time.monotonic() - started)

    return stats


def _report(seen: int, stats: store.Stats, elapsed: float) -> None:
    rate = stats.embeddings_computed / elapsed if elapsed else 0.0
    line = (
        f"разделов {seen}, чанков {stats.chunks_written}, "
        f"эмбеддингов {stats.embeddings_computed} ({rate:.0f}/с), "
        f"из кэша {stats.embeddings_reused}, без изменений {stats.sections_unchanged}"
    )
    print(line, file=sys.stderr, flush=True)


def _vectors_for(
    chunks: list[Chunk],
    cache: dict[str, str],
    embedder: Embedder,
    stats: store.Stats,
) -> list[str]:
    hashes = [store.text_hash(chunk.text) for chunk in chunks]
    pairs = zip(chunks, hashes, strict=True)
    missing = [chunk.text for chunk, digest in pairs if digest not in cache]

    if missing:
        for text, vector in zip(missing, embedder.encode(missing), strict=True):
            cache[store.text_hash(text)] = store.as_vector(vector)
        stats.embeddings_computed += len(missing)

    stats.embeddings_reused += len(hashes) - len(missing)

    return [cache[digest] for digest in hashes]
