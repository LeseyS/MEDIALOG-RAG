from __future__ import annotations

import hashlib
from dataclasses import dataclass
from typing import TYPE_CHECKING, Any

from medialog_prep.chm.content import to_content
from medialog_prep.navigation import resolve_all
from medialog_prep.source import SOURCE_ENCODING, content_zone

if TYPE_CHECKING:
    from collections.abc import Iterator
    from pathlib import Path

    from medialog_prep.chm.content import ImageRef
    from medialog_prep.chm.toc import TocNode
    from medialog_prep.source import SourceCatalog


@dataclass(frozen=True)
class Section:
    key: str
    source_path: str
    title: str
    breadcrumbs: tuple[str, ...]
    markdown: str
    images: tuple[ImageRef, ...]
    chm_link: str
    version: str
    content_hash: str

    @property
    def is_empty(self) -> bool:
        return not self.markdown.strip()


def section_key(source_path: str) -> str:
    return source_path.rsplit(".", 1)[0]


def chm_link(chm_file: str, source_path: str) -> str:
    return f"ms-its:{chm_file}::/{source_path}"


def content_hash(markdown: str) -> str:
    return hashlib.sha256(markdown.encode("utf-8")).hexdigest()


def build(
    catalog: SourceCatalog,
    toc: tuple[TocNode, ...],
    version: str,
    chm_file: str,
) -> Iterator[Section]:
    for nav in resolve_all(catalog, toc):
        raw = catalog.read_bytes(_as_path(catalog, nav.local))
        content = to_content(content_zone(raw).decode(SOURCE_ENCODING))

        yield Section(
            key=section_key(nav.local),
            source_path=nav.local,
            title=nav.title,
            breadcrumbs=nav.breadcrumbs,
            markdown=content.markdown,
            images=content.images,
            chm_link=chm_link(chm_file, nav.local),
            version=version,
            content_hash=content_hash(content.markdown),
        )


def _as_path(catalog: SourceCatalog, local: str) -> Path:
    return catalog.root.joinpath(local).relative_to(catalog.root)


def to_row(section: Section) -> dict[str, Any]:
    return {
        "key": section.key,
        "source_path": section.source_path,
        "title": section.title,
        "breadcrumbs": list(section.breadcrumbs),
        "markdown": section.markdown,
        "images": [
            {"src": image.src, "alt": image.alt, "caption": image.caption}
            for image in section.images
        ],
        "chm_link": section.chm_link,
        "version": section.version,
        "content_hash": section.content_hash,
    }
