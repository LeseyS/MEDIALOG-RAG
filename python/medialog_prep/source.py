from __future__ import annotations

from dataclasses import dataclass
from enum import StrEnum
from pathlib import Path

SOURCE_ENCODING = "cp1251"

CONTENT_START_MARKER = b"<!--ZOOMRESTART-->"
CONTENT_END_MARKER = b"<!--ZOOMSTOP-->"

PAGE_SUFFIXES = frozenset({".htm", ".html"})
IMAGE_SUFFIXES = frozenset({".png", ".jpg", ".jpeg", ".gif"})
ASSET_SUFFIXES = frozenset({".css", ".js"})
TOC_SUFFIX = ".hhc"
INDEX_SUFFIX = ".hhk"


class FileKind(StrEnum):
    PAGE = "page"
    IMAGE = "image"
    TOC = "toc"
    INDEX = "index"
    ASSET = "asset"
    OTHER = "other"


def classify(path: Path) -> FileKind:
    suffix = path.suffix.lower()

    if suffix in PAGE_SUFFIXES:
        return FileKind.PAGE
    if suffix in IMAGE_SUFFIXES:
        return FileKind.IMAGE
    if suffix == TOC_SUFFIX:
        return FileKind.TOC
    if suffix == INDEX_SUFFIX:
        return FileKind.INDEX
    if suffix in ASSET_SUFFIXES:
        return FileKind.ASSET
    return FileKind.OTHER


@dataclass(frozen=True)
class SourceFile:
    path: Path
    kind: FileKind
    suffix: str
    size: int


class SourceCatalog:
    def __init__(self, root: Path) -> None:
        if not root.is_dir():
            raise NotADirectoryError(f"source directory not found: {root}")

        self._root = root

    @property
    def root(self) -> Path:
        return self._root

    def files(self) -> list[SourceFile]:
        found: list[SourceFile] = []

        for path in sorted(self._root.rglob("*")):
            if not path.is_file():
                continue

            found.append(
                SourceFile(
                    path=path.relative_to(self._root),
                    kind=classify(path),
                    suffix=path.suffix.lower(),
                    size=path.stat().st_size,
                )
            )

        return found

    def of_kind(self, kind: FileKind) -> list[SourceFile]:
        return [f for f in self.files() if f.kind == kind]

    def read_bytes(self, relative: Path) -> bytes:
        return (self._root / relative).read_bytes()

    def read_text(self, relative: Path) -> str:
        return self.read_bytes(relative).decode(SOURCE_ENCODING)

    def toc_file(self) -> SourceFile:
        return self._single(FileKind.TOC, TOC_SUFFIX)

    def index_file(self) -> SourceFile:
        return self._single(FileKind.INDEX, INDEX_SUFFIX)

    def _single(self, kind: FileKind, suffix: str) -> SourceFile:
        found = self.of_kind(kind)

        if not found:
            raise FileNotFoundError(f"no {suffix} file in {self._root}")
        if len(found) > 1:
            names = ", ".join(str(f.path) for f in found)
            raise ValueError(f"expected exactly one {suffix} file, found: {names}")

        return found[0]


def content_zone(raw: bytes) -> bytes:
    start = raw.rfind(CONTENT_START_MARKER)
    if start < 0:
        raise ValueError("content start marker not found")

    start += len(CONTENT_START_MARKER)

    end = raw.find(CONTENT_END_MARKER, start)
    if end < 0:
        raise ValueError("content end marker not found")

    return raw[start:end]


def has_content_markers(raw: bytes) -> bool:
    start = raw.rfind(CONTENT_START_MARKER)
    return start >= 0 and raw.find(CONTENT_END_MARKER, start) >= 0
