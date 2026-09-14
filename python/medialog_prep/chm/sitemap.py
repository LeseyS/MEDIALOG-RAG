from __future__ import annotations

from typing import TYPE_CHECKING, cast

from lxml import html as lxml_html

if TYPE_CHECKING:
    from lxml.html import HtmlElement

SITEMAP_TYPE = "text/sitemap"


def parse_document(text: str) -> HtmlElement:
    return lxml_html.fromstring(text)


def top_level_lists(root: HtmlElement) -> list[HtmlElement]:
    body = root.find("body")
    container = root if body is None else body

    return cast("list[HtmlElement]", container.findall("ul"))


def sitemap_params(item: HtmlElement) -> dict[str, list[str]]:
    params: dict[str, list[str]] = {}

    for obj in item.findall("object"):
        if obj.get("type", "").lower() != SITEMAP_TYPE:
            continue

        for param in obj.findall("param"):
            name = param.get("name")
            if name is None:
                continue

            params.setdefault(name, []).append(param.get("value", ""))

    return params


def first_param(params: dict[str, list[str]], name: str) -> str:
    values = params.get(name)
    return values[0] if values else ""


def strip_anchor(local: str) -> str:
    return local.split("#", 1)[0]
