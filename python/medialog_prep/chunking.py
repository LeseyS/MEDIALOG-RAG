from __future__ import annotations

from collections.abc import Callable
from dataclasses import dataclass
from typing import TYPE_CHECKING, Any

if TYPE_CHECKING:
    from collections.abc import Iterable, Iterator

    from medialog_prep.sections import Section

TokenCounter = Callable[[str], int]

TABLE_SEPARATOR_PREFIX = "| ---"
CODE_FENCE = "```"
BREADCRUMB_JOIN = " → "


@dataclass(frozen=True)
class Config:
    target: int = 400
    minimum: int = 120
    overlap: float = 0.15

    @property
    def overlap_tokens(self) -> int:
        return max(1, int(self.target * self.overlap))


@dataclass(frozen=True)
class Chunk:
    section_key: str
    ordinal: int
    text: str
    tokens: int


def blocks_of(markdown: str) -> list[str]:
    return [block.strip() for block in markdown.split("\n\n") if block.strip()]


def is_table(block: str) -> bool:
    lines = block.splitlines()

    if len(lines) <= 2:
        return False

    return lines[0].startswith("|") and lines[1].startswith(TABLE_SEPARATOR_PREFIX)


def is_code(block: str) -> bool:
    return block.startswith(CODE_FENCE)


def split_block(block: str, count: TokenCounter, limit: int) -> list[str]:
    if count(block) <= limit:
        return [block]

    lines = block.splitlines()

    if is_table(block):
        return _pack_lines(lines[2:], lines[:2], count, limit)
    if is_code(block):
        return _pack_lines(lines[1:-1], [CODE_FENCE], count, limit, suffix=[CODE_FENCE])

    return _pack_lines(lines, [], count, limit)


def _pack_lines(
    lines: list[str],
    header: list[str],
    count: TokenCounter,
    limit: int,
    suffix: list[str] | None = None,
) -> list[str]:
    tail = suffix or []
    parts: list[str] = []
    current: list[str] = []

    def flush() -> None:
        if current:
            parts.append("\n".join([*header, *current, *tail]))
            current.clear()

    for line in lines:
        candidate = "\n".join([*header, *current, line, *tail])
        if current and count(candidate) > limit:
            flush()
        current.append(line)

    flush()

    return parts or ["\n".join([*header, *lines, *tail])]


def prefix_of(section: Section) -> str:
    return BREADCRUMB_JOIN.join(section.breadcrumbs)


def chunk_section(section: Section, count: TokenCounter, config: Config) -> list[Chunk]:
    prefix = prefix_of(section)
    budget = config.target - count(prefix) - 2
    if budget < config.minimum:
        budget = config.minimum

    units: list[str] = []
    for block in blocks_of(section.markdown):
        units.extend(split_block(block, count, budget))

    if not units:
        return []

    return _assemble(section.key, prefix, units, count, config, budget)


def _assemble(
    key: str,
    prefix: str,
    units: list[str],
    count: TokenCounter,
    config: Config,
    budget: int,
) -> list[Chunk]:
    groups: list[list[str]] = []
    current: list[str] = []

    for unit in units:
        if current and count("\n\n".join([*current, unit])) > budget:
            groups.append(current)
            tail = _overlap_tail(current, count, config.overlap_tokens)
            current = tail if count("\n\n".join([*tail, unit])) <= budget else []
        current.append(unit)

    if current:
        groups.append(current)

    groups = _merge_short_tail(groups, count, config.minimum, budget)

    chunks: list[Chunk] = []
    for ordinal, group in enumerate(groups):
        body = "\n\n".join(group)
        text = f"{prefix}\n\n{body}" if prefix else body
        chunks.append(Chunk(section_key=key, ordinal=ordinal, text=text, tokens=count(text)))

    return chunks


def _overlap_tail(group: list[str], count: TokenCounter, wanted: int) -> list[str]:
    tail: list[str] = []
    total = 0

    for unit in reversed(group):
        size = count(unit)
        if tail and total + size > wanted:
            break
        tail.insert(0, unit)
        total += size
        if total >= wanted:
            break

    return tail


def _merge_short_tail(
    groups: list[list[str]], count: TokenCounter, minimum: int, budget: int
) -> list[list[str]]:
    if len(groups) < 2:
        return groups

    last = groups[-1]
    if count("\n\n".join(last)) >= minimum:
        return groups

    merged = [*groups[-2], *[unit for unit in last if unit not in groups[-2]]]
    if count("\n\n".join(merged)) > budget * 1.5:
        return groups

    return [*groups[:-2], merged]


def chunk_all(sections: Iterable[Section], count: TokenCounter, config: Config) -> Iterator[Chunk]:
    for section in sections:
        yield from chunk_section(section, count, config)


def to_row(chunk: Chunk) -> dict[str, Any]:
    return {
        "section_key": chunk.section_key,
        "ordinal": chunk.ordinal,
        "text": chunk.text,
        "tokens": chunk.tokens,
    }
