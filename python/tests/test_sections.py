from __future__ import annotations

from medialog_prep import sections
from medialog_prep.chm.toc import TocNode
from medialog_prep.source import FileKind, SourceCatalog

VERSION = "MEDIALOG_HELP_8108_15092025(V082025)"


def test_section_key_drops_extension() -> None:
    assert sections.section_key("access_rights_and_users_password.htm") == (
        "access_rights_and_users_password"
    )


def test_chm_link_format() -> None:
    link = sections.chm_link("MEDIALOG.chm", "admin_user_access.htm")

    assert link == "ms-its:MEDIALOG.chm::/admin_user_access.htm"


def test_content_hash_is_stable() -> None:
    first = sections.content_hash("Настройка паролей")
    second = sections.content_hash("Настройка паролей")

    assert first == second
    assert first != sections.content_hash("Настройка паролей.")


def test_build_covers_every_page(catalog: SourceCatalog, toc: tuple[TocNode, ...]) -> None:
    built = list(sections.build(catalog, toc, VERSION, "MEDIALOG.chm"))

    assert len(built) == len(catalog.of_kind(FileKind.PAGE))
    assert all(not section.is_empty for section in built)
    assert all(section.breadcrumbs for section in built)
    assert all(section.version == VERSION for section in built)


def test_row_is_json_ready(catalog: SourceCatalog, toc: tuple[TocNode, ...]) -> None:
    section = next(iter(sections.build(catalog, toc, VERSION, "MEDIALOG.chm")))
    row = sections.to_row(section)

    assert set(row) == {
        "key",
        "source_path",
        "title",
        "breadcrumbs",
        "markdown",
        "images",
        "chm_link",
        "version",
        "content_hash",
    }
    assert isinstance(row["breadcrumbs"], list)
    assert isinstance(row["images"], list)
