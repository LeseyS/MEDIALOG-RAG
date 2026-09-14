from __future__ import annotations

from collections.abc import Iterator
from dataclasses import dataclass, field
from typing import TYPE_CHECKING

from medialog_prep.chm.sitemap import (
    first_param,
    parse_document,
    sitemap_params,
    strip_anchor,
    top_level_lists,
)
from medialog_prep.text import normalize

if TYPE_CHECKING:
    from lxml.html import HtmlElement


@dataclass(frozen=True)
class TocNode:
    name: str
    local: str
    children: tuple[TocNode, ...] = field(default=())


def parse_toc(text: str) -> tuple[TocNode, ...]:
    root = parse_document(text)

    nodes: list[TocNode] = []
    for unordered_list in top_level_lists(root):
        nodes.extend(_parse_list(unordered_list))

    return tuple(nodes)


def _parse_list(unordered_list: HtmlElement) -> list[TocNode]:
    nodes: list[TocNode] = []

    for item in unordered_list.findall("li"):
        params = sitemap_params(item)
        if not params:
            continue

        children: list[TocNode] = []
        for nested in item.findall("ul"):
            children.extend(_parse_list(nested))

        nodes.append(
            TocNode(
                name=normalize(first_param(params, "Name")),
                local=first_param(params, "Local"),
                children=tuple(children),
            )
        )

    return nodes


def walk(nodes: tuple[TocNode, ...]) -> Iterator[tuple[TocNode, tuple[str, ...]]]:
    for node in nodes:
        yield from _walk_node(node, ())


def _walk_node(
    node: TocNode, prefix: tuple[str, ...]
) -> Iterator[tuple[TocNode, tuple[str, ...]]]:
    path = (*prefix, node.name)
    yield node, path

    for child in node.children:
        yield from _walk_node(child, path)


def page_locals(nodes: tuple[TocNode, ...]) -> set[str]:
    return {strip_anchor(node.local) for node, _ in walk(nodes) if strip_anchor(node.local)}


def breadcrumbs(nodes: tuple[TocNode, ...], local: str) -> tuple[str, ...] | None:
    wanted = strip_anchor(local)

    for node, path in walk(nodes):
        if strip_anchor(node.local) == wanted:
            return path

    return None
