from __future__ import annotations

from pathlib import Path

from medialog_prep.chm.page import parse_header
from medialog_prep.navigation import Origin, PageNav, build_report, divergences, render
from medialog_prep.source import SourceCatalog

ORPHANS = (
    "admin_cards_dbdataservicemode_inout_otherdb.htm",
    "mediafin_serves.htm",
    "preparation_fales.htm",
)


def by_local(navs: list[PageNav], local: str) -> PageNav:
    return next(nav for nav in navs if nav.local == local)


def test_every_page_gets_breadcrumbs(navs: list[PageNav]) -> None:
    assert navs
    assert all(nav.breadcrumbs for nav in navs)
    assert all(nav.title for nav in navs)


def test_breadcrumbs_come_from_page_header(navs: list[PageNav]) -> None:
    nav = by_local(navs, "access_rights_and_users_password.htm")

    assert nav.origin is Origin.HEADER
    assert nav.breadcrumbs == (
        "АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ",
        "ПОЛЬЗОВАТЕЛИ МИС МЕДИАЛОГ",
        "Основные настройки пользователей МИС МЕДИАЛОГ",
        "Настройка правил учета паролей пользователей",
    )
    assert nav.breadcrumbs == nav.from_toc


def test_root_page_falls_back_to_toc(navs: list[PageNav]) -> None:
    nav = by_local(navs, "administration.htm")

    assert nav.origin is Origin.TOC
    assert nav.breadcrumbs == ("АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ",)


def test_page_without_header_falls_back_to_toc(navs: list[PageNav]) -> None:
    nav = by_local(navs, "mediafin_kassa_taxes.htm")

    assert nav.origin is Origin.TOC
    assert len(nav.breadcrumbs) == 4
    assert nav.breadcrumbs[-1] == "Настройка печати налогов в чеках"


def test_orphan_falls_back_to_own_title(navs: list[PageNav]) -> None:
    nav = by_local(navs, "mediafin_serves.htm")

    assert nav.is_orphan
    assert nav.origin is Origin.TITLE
    assert nav.title == "Группы услуг"
    assert nav.breadcrumbs == ("Группы услуг",)


def test_orphan_crumbs_paragraph_has_no_links(catalog: SourceCatalog) -> None:
    raw = catalog.read_bytes(Path("mediafin_serves.htm"))

    assert b'class="crumbs"' in raw
    assert parse_header(raw).crumbs == ()


def test_orphans_are_reported(navs: list[PageNav]) -> None:
    assert build_report(navs).orphans == ORPHANS


def test_known_divergence_is_detected(navs: list[PageNav]) -> None:
    found = {d.local: d for d in divergences(navs)}
    item = found["admin_access_rights_descr_vip_patients.htm"]

    assert item.page[-1] == "VIP-пациенты"
    assert item.toc[-1] == "VIP пациенты"
    assert not item.case_only


def test_report_mentions_orphans_and_divergences(navs: list[PageNav]) -> None:
    text = render(build_report(navs))

    for orphan in ORPHANS:
        assert orphan in text
    assert "VIP-пациенты" in text
