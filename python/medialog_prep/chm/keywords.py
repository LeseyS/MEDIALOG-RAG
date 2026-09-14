from __future__ import annotations

from dataclasses import dataclass

from medialog_prep.chm.sitemap import (
    first_param,
    parse_document,
    sitemap_params,
    strip_anchor,
    top_level_lists,
)
from medialog_prep.text import normalize


@dataclass(frozen=True)
class Keyword:
    name: str
    locals: tuple[str, ...]


def parse_keywords(text: str) -> tuple[Keyword, ...]:
    root = parse_document(text)

    found: list[Keyword] = []
    for unordered_list in top_level_lists(root):
        for item in unordered_list.iter("li"):
            params = sitemap_params(item)
            if not params:
                continue

            name = normalize(first_param(params, "Name"))
            if not name:
                continue

            targets = tuple(strip_anchor(value) for value in params.get("Local", []) if value)
            found.append(Keyword(name=name, locals=targets))

    return tuple(found)
