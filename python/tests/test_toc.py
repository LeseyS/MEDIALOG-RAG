from __future__ import annotations

import pytest

from medialog_prep.chm.toc import TocNode, breadcrumbs, page_locals, walk

EXPECTED_TOC_PAGES = 2365


def test_toc_page_count(toc: tuple[TocNode, ...]) -> None:
    assert len(page_locals(toc)) == EXPECTED_TOC_PAGES


def test_breadcrumbs_match_page_navigation(toc: tuple[TocNode, ...]) -> None:
    path = breadcrumbs(toc, "access_rights_and_users_password.htm")

    assert path == (
        "АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ",
        "ПОЛЬЗОВАТЕЛИ МИС МЕДИАЛОГ",
        "Основные настройки пользователей МИС МЕДИАЛОГ",
        "Настройка правил учета паролей пользователей",
    )


@pytest.mark.parametrize(
    "orphan",
    [
        "admin_cards_dbdataservicemode_inout_otherdb.htm",
        "mediafin_serves.htm",
        "preparation_fales.htm",
    ],
)
def test_orphans_are_absent_from_toc(toc: tuple[TocNode, ...], orphan: str) -> None:
    assert breadcrumbs(toc, orphan) is None


def test_anchor_is_stripped(toc: tuple[TocNode, ...]) -> None:
    assert breadcrumbs(toc, "introduction.htm#anything") == breadcrumbs(toc, "introduction.htm")


def test_tree_is_nested(toc: tuple[TocNode, ...]) -> None:
    depths = {len(path) for _, path in walk(toc)}

    assert max(depths) > 1
    assert min(depths) == 1
