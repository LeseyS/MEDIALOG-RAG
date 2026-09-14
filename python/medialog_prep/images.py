from __future__ import annotations

import shutil
from dataclasses import dataclass
from typing import TYPE_CHECKING, Any

if TYPE_CHECKING:
    from collections.abc import Iterable, Iterator
    from pathlib import Path

    from medialog_prep.sections import Section
    from medialog_prep.source import SourceCatalog

IMAGES_DIR = "images"


@dataclass(frozen=True)
class ImageRecord:
    image_key: str
    section_key: str
    source_path: str
    stored_path: str
    caption: str
    ordinal: int


@dataclass(frozen=True)
class CopyResult:
    copied: int
    skipped: int
    missing: tuple[str, ...]


def collect(sections: Iterable[Section]) -> Iterator[ImageRecord]:
    for section in sections:
        seen: set[str] = set()
        ordinal = 0

        for image in section.images:
            if not image.src or image.src in seen:
                continue

            seen.add(image.src)
            yield ImageRecord(
                image_key=image.src,
                section_key=section.key,
                source_path=image.src,
                stored_path=f"{IMAGES_DIR}/{image.src}",
                caption=image.caption or image.alt,
                ordinal=ordinal,
            )
            ordinal += 1


def copy_files(catalog: SourceCatalog, keys: Iterable[str], target: Path) -> CopyResult:
    target.mkdir(parents=True, exist_ok=True)

    copied = 0
    skipped = 0
    missing: list[str] = []

    for key in sorted(set(keys)):
        source = catalog.root / key
        if not source.is_file():
            missing.append(key)
            continue

        destination = target / key
        if destination.is_file() and destination.stat().st_size == source.stat().st_size:
            skipped += 1
            continue

        shutil.copy2(source, destination)
        copied += 1

    return CopyResult(copied=copied, skipped=skipped, missing=tuple(missing))


def to_row(record: ImageRecord) -> dict[str, Any]:
    return {
        "image_key": record.image_key,
        "section_key": record.section_key,
        "source_path": record.source_path,
        "stored_path": record.stored_path,
        "caption": record.caption,
        "ordinal": record.ordinal,
    }
