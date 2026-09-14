from __future__ import annotations

from medialog_prep import store


def test_text_hash_is_stable() -> None:
    assert store.text_hash("Настройка паролей") == store.text_hash("Настройка паролей")
    assert store.text_hash("Настройка паролей") != store.text_hash("Настройка паролей.")


def test_text_hash_is_sha256_hex() -> None:
    digest = store.text_hash("любой текст")

    assert len(digest) == 64
    assert set(digest) <= set("0123456789abcdef")


def test_vector_literal_format() -> None:
    assert store.as_vector([0.5, -0.25, 0.0]) == "[0.5,-0.25,0.0]"


def test_vector_literal_round_trips_float32() -> None:
    import struct

    values = [struct.unpack("f", struct.pack("f", v))[0] for v in (0.0275116, -1 / 3, 1e-8)]
    literal = store.as_vector(values)
    parsed = [float(x) for x in literal.strip("[]").split(",")]

    assert parsed == values


def test_vector_literal_is_parsable_length() -> None:
    literal = store.as_vector([0.1] * 1024)

    assert literal.startswith("[")
    assert literal.endswith("]")
    assert literal.count(",") == 1023


def test_stats_render_lists_every_counter() -> None:
    text = store.Stats(sections_written=2, chunks_written=7).render()

    assert "разделов записано     2" in text
    assert "чанков записано       7" in text
