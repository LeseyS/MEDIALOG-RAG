from __future__ import annotations

from collections import Counter
from dataclasses import dataclass
from typing import TYPE_CHECKING

from medialog_prep.chm.keywords import parse_keywords
from medialog_prep.chm.toc import page_locals, parse_toc
from medialog_prep.source import FileKind, has_content_markers

if TYPE_CHECKING:
    from pathlib import Path

    from medialog_prep.source import SourceCatalog


@dataclass(frozen=True)
class Inventory:
    root: Path
    version: str
    pages: int
    pages_with_markers: int
    images: dict[str, int]
    assets: int
    others: int
    toc_file: str
    index_file: str
    toc_pages: int
    keywords: int
    orphans: tuple[str, ...]

    @property
    def total_images(self) -> int:
        return sum(self.images.values())


def build(catalog: SourceCatalog) -> Inventory:
    files = catalog.files()

    toc_file = catalog.toc_file()
    index_file = catalog.index_file()

    toc = parse_toc(catalog.read_text(toc_file.path))
    keywords = parse_keywords(catalog.read_text(index_file.path))
    in_toc = page_locals(toc)

    pages = [f for f in files if f.kind is FileKind.PAGE]
    orphans = tuple(sorted(str(f.path) for f in pages if str(f.path) not in in_toc))

    images = Counter(f.suffix for f in files if f.kind is FileKind.IMAGE)

    with_markers = sum(1 for f in pages if has_content_markers(catalog.read_bytes(f.path)))

    return Inventory(
        root=catalog.root,
        version=toc_file.path.stem,
        pages=len(pages),
        pages_with_markers=with_markers,
        images=dict(sorted(images.items())),
        assets=sum(1 for f in files if f.kind is FileKind.ASSET),
        others=sum(1 for f in files if f.kind is FileKind.OTHER),
        toc_file=str(toc_file.path),
        index_file=str(index_file.path),
        toc_pages=len(in_toc),
        keywords=len(keywords),
        orphans=orphans,
    )


def render(inventory: Inventory) -> str:
    images = ", ".join(
        f"{suffix.lstrip('.')} {count}" for suffix, count in inventory.images.items()
    )

    lines = [
        f"каталог           {inventory.root}",
        f"версия            {inventory.version}",
        f"страницы          {inventory.pages}",
        f"  с маркерами     {inventory.pages_with_markers}",
        f"картинки          {inventory.total_images} ({images})",
        f"обвязка           {inventory.assets}",
        f"прочее            {inventory.others}",
        f"оглавление        {inventory.toc_file}",
        f"  страниц в нём   {inventory.toc_pages}",
        f"индекс            {inventory.index_file}",
        f"  ключевых слов   {inventory.keywords}",
        f"страницы-сироты   {len(inventory.orphans)}",
    ]
    lines.extend(f"  {orphan}" for orphan in inventory.orphans)

    return "\n".join(lines)
