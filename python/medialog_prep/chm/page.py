from __future__ import annotations

import re
from dataclasses import dataclass
from typing import TYPE_CHECKING

from medialog_prep.chm.sitemap import parse_document, strip_anchor
from medialog_prep.source import CONTENT_START_MARKER, SOURCE_ENCODING
from medialog_prep.text import normalize

if TYPE_CHECKING:
    from lxml.html import HtmlElement

CRUMBS_CLASS = "crumbs"
HEADING_CLASS_PREFIX = "p_Заголовок"

_HEADING_LEVEL = re.compile(rf"^{HEADING_CLASS_PREFIX}(\d)")


@dataclass(frozen=True)
class Crumb:
    name: str
    local: str


@dataclass(frozen=True)
class PageHeader:
    title: str
    level: int
    crumbs: tuple[Crumb, ...]
    document_title: str

    @property
    def best_title(self) -> str:
        return self.title or self.document_title

    @property
    def breadcrumbs(self) -> tuple[str, ...]:
        return (*(crumb.name for crumb in self.crumbs), self.best_title)


def header_markup(raw: bytes) -> str:
    marker = raw.rfind(CONTENT_START_MARKER)
    head = raw if marker < 0 else raw[:marker]

    return head.decode(SOURCE_ENCODING)


def parse_header(raw: bytes) -> PageHeader:
    root = parse_document(header_markup(raw))
    title, level = _find_title(root)

    return PageHeader(
        title=title,
        level=level,
        crumbs=_find_crumbs(root),
        document_title=_find_document_title(root),
    )


def _find_title(root: HtmlElement) -> tuple[str, int]:
    for paragraph in root.iter("p"):
        match = _HEADING_LEVEL.match(paragraph.get("class", ""))
        if match is None:
            continue

        return normalize(paragraph.text_content()), int(match.group(1))

    return "", 0


def _find_document_title(root: HtmlElement) -> str:
    for element in root.iter("title"):
        return normalize(element.text_content())

    return ""


def _find_crumbs(root: HtmlElement) -> tuple[Crumb, ...]:
    crumbs: list[Crumb] = []

    for paragraph in root.iter("p"):
        if paragraph.get("class", "") != CRUMBS_CLASS:
            continue

        for link in paragraph.iter("a"):
            name = normalize(link.text_content())
            local = strip_anchor(link.get("href", ""))
            if name and local:
                crumbs.append(Crumb(name=name, local=local))

        break

    return tuple(crumbs)
