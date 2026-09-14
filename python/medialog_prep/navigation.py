from __future__ import annotations

from dataclasses import dataclass
from enum import StrEnum
from typing import TYPE_CHECKING

from medialog_prep.chm.page import parse_header
from medialog_prep.chm.toc import breadcrumbs as toc_breadcrumbs
from medialog_prep.source import FileKind

if TYPE_CHECKING:

    from medialog_prep.chm.toc import TocNode
    from medialog_prep.source import SourceCatalog


class Origin(StrEnum):
    HEADER = "header"
    TOC = "toc"
    TITLE = "title"


@dataclass(frozen=True)
class PageNav:
    local: str
    title: str
    breadcrumbs: tuple[str, ...]
    origin: Origin
    from_toc: tuple[str, ...] | None

    @property
    def is_orphan(self) -> bool:
        return self.from_toc is None


@dataclass(frozen=True)
class Divergence:
    local: str
    page: tuple[str, ...]
    toc: tuple[str, ...]

    @property
    def case_only(self) -> bool:
        page = tuple(part.casefold() for part in self.page)
        toc = tuple(part.casefold() for part in self.toc)

        return page == toc


def resolve_page(local: str, raw: bytes, toc: tuple[TocNode, ...]) -> PageNav:
    header = parse_header(raw)
    from_toc = toc_breadcrumbs(toc, local)

    if header.crumbs and header.best_title:
        return PageNav(local, header.best_title, header.breadcrumbs, Origin.HEADER, from_toc)

    if from_toc is not None:
        return PageNav(local, from_toc[-1], from_toc, Origin.TOC, from_toc)

    title = header.best_title or local
    return PageNav(local, title, (title,), Origin.TITLE, None)


def resolve_all(catalog: SourceCatalog, toc: tuple[TocNode, ...]) -> list[PageNav]:
    return [
        resolve_page(str(page.path), catalog.read_bytes(page.path), toc)
        for page in catalog.of_kind(FileKind.PAGE)
    ]


def divergences(navs: list[PageNav]) -> list[Divergence]:
    found: list[Divergence] = []

    for nav in navs:
        if nav.origin is not Origin.HEADER or nav.from_toc is None:
            continue
        if nav.breadcrumbs != nav.from_toc:
            found.append(Divergence(nav.local, nav.breadcrumbs, nav.from_toc))

    return found


@dataclass(frozen=True)
class Report:
    total: int
    by_origin: dict[Origin, int]
    matched: int
    case_only: tuple[Divergence, ...]
    diverged: tuple[Divergence, ...]
    orphans: tuple[str, ...]


def build_report(navs: list[PageNav]) -> Report:
    found = divergences(navs)
    case_only = tuple(d for d in found if d.case_only)
    diverged = tuple(d for d in found if not d.case_only)

    by_origin = dict.fromkeys(Origin, 0)
    for nav in navs:
        by_origin[nav.origin] += 1

    compared = sum(1 for nav in navs if nav.origin is Origin.HEADER and nav.from_toc is not None)

    return Report(
        total=len(navs),
        by_origin=by_origin,
        matched=compared - len(found),
        case_only=case_only,
        diverged=diverged,
        orphans=tuple(sorted(nav.local for nav in navs if nav.is_orphan)),
    )


def render(report: Report) -> str:
    lines = [
        f"страниц всего          {report.total}",
        f"  путь из шапки        {report.by_origin[Origin.HEADER]}",
        f"  путь из оглавления   {report.by_origin[Origin.TOC]}",
        f"  только заголовок     {report.by_origin[Origin.TITLE]}",
        "",
        f"сверено с оглавлением  {report.matched + len(report.case_only) + len(report.diverged)}",
        f"  совпало              {report.matched}",
        f"  различие в регистре  {len(report.case_only)}",
        f"  различие по существу {len(report.diverged)}",
        "",
        f"страницы-сироты        {len(report.orphans)}",
    ]
    lines.extend(f"  {orphan}" for orphan in report.orphans)

    if report.diverged:
        lines.append("")
        lines.append("расхождения по существу:")
        for item in report.diverged:
            lines.append(f"  {item.local}")
            lines.append(f"     страница: {item.page[-1]}")
            lines.append(f"     .hhc    : {item.toc[-1]}")

    return "\n".join(lines)


def to_rows(navs: list[PageNav]) -> list[dict[str, object]]:
    return [
        {
            "local": nav.local,
            "title": nav.title,
            "breadcrumbs": list(nav.breadcrumbs),
            "origin": str(nav.origin),
            "orphan": nav.is_orphan,
        }
        for nav in navs
    ]
