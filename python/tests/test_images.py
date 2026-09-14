from __future__ import annotations

from pathlib import Path

from medialog_prep import images, sections
from medialog_prep.chm.toc import TocNode
from medialog_prep.source import SourceCatalog

VERSION = "MEDIALOG_HELP_8108_15092025(V082025)"
CHROME = {"btn_prev_n.gif", "btn_home_n.gif", "header_bg.jpg", "spacer.gif"}


def records(catalog: SourceCatalog, toc: tuple[TocNode, ...]) -> list[images.ImageRecord]:
    built = sections.build(catalog, toc, VERSION, "MEDIALOG.chm")

    return list(images.collect(built))


def test_every_record_has_a_parent_section(
    catalog: SourceCatalog, toc: tuple[TocNode, ...]
) -> None:
    collected = records(catalog, toc)

    assert collected
    assert all(record.section_key for record in collected)


def test_ordinal_is_sequential_inside_section(
    catalog: SourceCatalog, toc: tuple[TocNode, ...]
) -> None:
    by_section: dict[str, list[int]] = {}
    for record in records(catalog, toc):
        by_section.setdefault(record.section_key, []).append(record.ordinal)

    for ordinals in by_section.values():
        assert ordinals == list(range(len(ordinals)))


def test_image_is_not_duplicated_inside_one_section(
    catalog: SourceCatalog, toc: tuple[TocNode, ...]
) -> None:
    pairs = [(record.section_key, record.image_key) for record in records(catalog, toc)]

    assert len(pairs) == len(set(pairs))


def test_same_image_may_belong_to_several_sections(
    catalog: SourceCatalog, toc: tuple[TocNode, ...]
) -> None:
    keys = [record.image_key for record in records(catalog, toc)]

    assert len(keys) >= len(set(keys))


def test_help_chrome_is_never_referenced(
    catalog: SourceCatalog, toc: tuple[TocNode, ...]
) -> None:
    keys = {record.image_key for record in records(catalog, toc)}

    assert keys & CHROME == set()


def test_stored_path_is_relative_to_data_dir(
    catalog: SourceCatalog, toc: tuple[TocNode, ...]
) -> None:
    record = records(catalog, toc)[0]

    assert record.stored_path == f"images/{record.image_key}"


def test_copy_is_idempotent(
    catalog: SourceCatalog, toc: tuple[TocNode, ...], tmp_path: Path
) -> None:
    keys = [r.image_key for r in records(catalog, toc) if (catalog.root / r.image_key).is_file()]

    first = images.copy_files(catalog, keys, tmp_path)
    second = images.copy_files(catalog, keys, tmp_path)

    assert first.copied == len(set(keys))
    assert first.missing == ()
    assert second.copied == 0
    assert second.skipped == len(set(keys))


def test_missing_files_are_reported(catalog: SourceCatalog, tmp_path: Path) -> None:
    result = images.copy_files(catalog, ["no-such-image.png"], tmp_path)

    assert result.missing == ("no-such-image.png",)
    assert result.copied == 0


def test_row_is_json_ready(catalog: SourceCatalog, toc: tuple[TocNode, ...]) -> None:
    row = images.to_row(records(catalog, toc)[0])

    assert set(row) == {
        "image_key",
        "section_key",
        "source_path",
        "stored_path",
        "caption",
        "ordinal",
    }
