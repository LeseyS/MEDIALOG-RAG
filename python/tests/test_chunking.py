from __future__ import annotations

from itertools import pairwise

from medialog_prep.chunking import Chunk, Config, blocks_of, chunk_section, is_table, split_block
from medialog_prep.sections import Section

BREADCRUMBS = ("АДМИНИСТРИРОВАНИЕ", "ПОЛЬЗОВАТЕЛИ", "Пароли")
PREFIX = "АДМИНИСТРИРОВАНИЕ → ПОЛЬЗОВАТЕЛИ → Пароли"


def words(text: str) -> int:
    return len(text.split())


def make_section(markdown: str) -> Section:
    return Section(
        key="passwords",
        source_path="passwords.htm",
        title="Пароли",
        breadcrumbs=BREADCRUMBS,
        markdown=markdown,
        images=(),
        chm_link="ms-its:MEDIALOG.chm::/passwords.htm",
        version="V1",
        content_hash="hash",
    )


def table(rows: int) -> str:
    head = ["| поле | описание |", "| --- | --- |"]
    body = [f"| POLE_{i} | описание поля номер {i} |" for i in range(rows)]

    return "\n".join(head + body)


def chunks_of(markdown: str, config: Config) -> list[Chunk]:
    return chunk_section(make_section(markdown), words, config)


def test_every_chunk_starts_with_breadcrumbs() -> None:
    result = chunks_of("\n\n".join(f"Абзац номер {i} с текстом." for i in range(30)), Config(30, 8))

    assert result
    assert all(chunk.text.startswith(PREFIX) for chunk in result)


def test_ordinals_are_sequential() -> None:
    result = chunks_of("\n\n".join(f"Абзац номер {i} с текстом." for i in range(30)), Config(30, 8))

    assert [chunk.ordinal for chunk in result] == list(range(len(result)))


def test_short_section_yields_single_chunk() -> None:
    result = chunks_of("Короткий раздел.", Config(400, 10))

    assert len(result) == 1
    assert result[0].text == f"{PREFIX}\n\nКороткий раздел."


def test_empty_section_yields_nothing() -> None:
    assert chunks_of("   ", Config()) == []


def test_table_header_repeats_in_every_part() -> None:
    parts = split_block(table(40), words, 40)

    assert len(parts) > 1
    for part in parts:
        assert part.startswith("| поле | описание |")
        assert is_table(part)


def test_table_rows_are_not_broken() -> None:
    parts = split_block(table(40), words, 40)
    rows = [line for part in parts for line in part.splitlines() if line.startswith("| POLE_")]

    assert len(rows) == 40
    assert all(row.endswith("|") for row in rows)


def test_list_splits_between_items() -> None:
    listing = "\n".join(f"- пункт списка номер {i}" for i in range(40))
    parts = split_block(listing, words, 30)

    assert len(parts) > 1
    for part in parts:
        assert all(line.startswith("- ") for line in part.splitlines())


def test_consecutive_chunks_overlap() -> None:
    markdown = "\n\n".join(f"Абзац номер {i} с достаточно длинным текстом." for i in range(20))
    result = chunks_of(markdown, Config(target=40, minimum=8, overlap=0.25))

    assert len(result) > 2
    for previous, following in pairwise(result):
        previous_blocks = set(blocks_of(previous.text)[1:])
        following_blocks = set(blocks_of(following.text)[1:])
        assert previous_blocks & following_blocks


def test_chunks_respect_budget_when_units_are_small() -> None:
    config = Config(target=60, minimum=10)
    result = chunks_of("\n\n".join(f"Абзац номер {i}." for i in range(40)), config)

    assert all(chunk.tokens <= config.target for chunk in result)


def test_indivisible_unit_becomes_its_own_chunk() -> None:
    huge = "| поле | " + " ".join(f"слово{i}" for i in range(200)) + " |"
    markdown = f"| поле | описание |\n| --- | --- |\n{huge}"
    result = chunks_of(markdown, Config(target=40, minimum=8))

    assert len(result) == 1
    assert result[0].tokens > 40


def test_short_tail_is_merged_into_previous_chunk() -> None:
    markdown = "\n\n".join([*[f"Абзац номер {i} с текстом." for i in range(12)], "Хвост."])
    result = chunks_of(markdown, Config(target=30, minimum=12, overlap=0.0))

    assert result[-1].text.count("Хвост.") == 1
    assert words(blocks_of(result[-1].text)[-1]) >= 1
    assert len(result) >= 2
