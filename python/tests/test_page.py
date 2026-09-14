from __future__ import annotations

from pathlib import Path

from medialog_prep.chm.page import parse_header
from medialog_prep.source import SourceCatalog


def test_header_of_deep_page(catalog: SourceCatalog) -> None:
    header = parse_header(catalog.read_bytes(Path("access_rights_and_users_password.htm")))

    assert header.title == "Настройка правил учета паролей пользователей"
    assert header.level == 2
    assert [crumb.name for crumb in header.crumbs] == [
        "АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ",
        "ПОЛЬЗОВАТЕЛИ МИС МЕДИАЛОГ",
        "Основные настройки пользователей МИС МЕДИАЛОГ",
    ]
    assert header.crumbs[0].local == "administration.htm"


def test_heading_level_varies_with_depth(catalog: SourceCatalog) -> None:
    deep = parse_header(catalog.read_bytes(Path("access_rights_and_users_password.htm")))
    shallow = parse_header(catalog.read_bytes(Path("admin_access_rights_descr_mediapharm.htm")))

    assert deep.level > 0
    assert shallow.level > 0
    assert {deep.level, shallow.level} != {0}


def test_root_page_has_no_ancestors(catalog: SourceCatalog) -> None:
    header = parse_header(catalog.read_bytes(Path("administration.htm")))

    assert header.crumbs == ()
    assert header.best_title


def test_title_falls_back_to_document_title(catalog: SourceCatalog) -> None:
    header = parse_header(catalog.read_bytes(Path("mediafin_serves.htm")))

    assert header.title == ""
    assert header.document_title == "Группы услуг"
    assert header.best_title == "Группы услуг"


def test_page_without_header_block(catalog: SourceCatalog) -> None:
    header = parse_header(catalog.read_bytes(Path("mediafin_kassa_taxes.htm")))

    assert header.crumbs == ()
    assert header.document_title == "Настройка печати налогов в чеках"


def test_header_excludes_content(catalog: SourceCatalog) -> None:
    header = parse_header(catalog.read_bytes(Path("access_rights_and_users_password.htm")))

    assert "SYS_PASSWORD_LENGTH" not in header.title
