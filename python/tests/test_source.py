from __future__ import annotations

from pathlib import Path

import pytest

from medialog_prep.source import (
    FileKind,
    SourceCatalog,
    classify,
    content_zone,
    has_content_markers,
)


@pytest.mark.parametrize(
    ("name", "expected"),
    [
        ("access_rights_and_users_password.htm", FileKind.PAGE),
        ("shot.PNG", FileKind.IMAGE),
        ("photo.jpg", FileKind.IMAGE),
        ("btn_prev_n.gif", FileKind.IMAGE),
        ("help.hhc", FileKind.TOC),
        ("help.hhk", FileKind.INDEX),
        ("default.css", FileKind.ASSET),
        ("jquery.js", FileKind.ASSET),
        ("#IVB", FileKind.OTHER),
    ],
)
def test_classify(name: str, expected: FileKind) -> None:
    assert classify(Path(name)) is expected


def test_missing_source_directory() -> None:
    with pytest.raises(NotADirectoryError):
        SourceCatalog(Path("no-such-directory"))


def test_every_page_has_content_markers(catalog: SourceCatalog) -> None:
    pages = catalog.of_kind(FileKind.PAGE)
    assert pages

    without = [str(p.path) for p in pages if not has_content_markers(catalog.read_bytes(p.path))]
    assert without == []


def test_content_zone_drops_navigation(catalog: SourceCatalog) -> None:
    raw = catalog.read_bytes(Path("access_rights_and_users_password.htm"))
    zone = content_zone(raw).decode("cp1251")

    assert "SYS_PASSWORD_LENGTH" in zone
    assert 'class="crumbs"' not in zone
    assert "<script" not in zone
    assert "btn_prev_n.gif" not in zone


def test_content_zone_requires_markers() -> None:
    with pytest.raises(ValueError, match="content start marker not found"):
        content_zone(b"<html><body>nothing here</body></html>")


def test_cp1251_decoding(catalog: SourceCatalog) -> None:
    text = catalog.read_text(Path("access_rights_and_users_password.htm"))

    assert "Настройка правил учета паролей" in text
    assert "Ð" not in text
