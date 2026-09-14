from __future__ import annotations

import re
from dataclasses import dataclass, field
from typing import TYPE_CHECKING

from lxml import html as lxml_html

from medialog_prep.text import normalize

if TYPE_CHECKING:
    from lxml.html import HtmlElement

HEADING_CLASS = re.compile(r"^p_Заголовок(\d)")
LIST_CLASS_PREFIX = "p_Список"
CODE_CLASS_PREFIXES = ("p_CodeExample", "p_Ко")
WARNING_CLASS = "p_Внимание"
NOTE_CLASS = "p_Примечание"
CAPTION_SPAN_CLASS = "f_ImageCaption"
BULLET = "·"
NESTED_BULLETS = ("o", "§")

MAX_HEADING_LEVEL = 4


@dataclass(frozen=True)
class ImageRef:
    src: str
    alt: str
    caption: str


@dataclass
class _State:
    blocks: list[str] = field(default_factory=list)
    images: list[ImageRef] = field(default_factory=list)
    pending_list: list[str] = field(default_factory=list)
    pending_code: list[str] = field(default_factory=list)


@dataclass(frozen=True)
class Content:
    markdown: str
    images: tuple[ImageRef, ...]


def to_content(zone: str) -> Content:
    root = lxml_html.fragment_fromstring(zone, create_parent="div")
    state = _State()

    _render_children(root, state)
    _flush(state)

    markdown = "\n\n".join(block for block in state.blocks if block.strip())

    return Content(markdown=markdown.strip(), images=tuple(state.images))


def _render_children(element: HtmlElement, state: _State) -> None:
    for child in element:
        if not isinstance(child.tag, str):
            continue

        if child.tag == "p":
            _render_paragraph(child, state)
        elif child.tag == "table":
            _flush(state)
            _render_table(child, state)
        elif child.tag in {"div", "tbody", "thead"}:
            _render_children(child, state)
        elif child.tag == "img":
            _flush(state)
            state.blocks.append(_render_image(child, state))


def _render_paragraph(paragraph: HtmlElement, state: _State) -> None:
    class_name = paragraph.get("class", "")

    if _is_caption(paragraph):
        _flush(state)
        _attach_caption(normalize(paragraph.text_content()), state)
        return

    if class_name.startswith(CODE_CLASS_PREFIXES):
        state.pending_code.append(paragraph.text_content().rstrip())
        return

    _flush_code(state)

    text = _inline(paragraph)
    images = list(paragraph.iter("img"))

    heading = HEADING_CLASS.match(class_name)
    if heading is not None and text:
        _flush_list(state)
        level = min(int(heading.group(1)), MAX_HEADING_LEVEL)
        state.blocks.append(f"{'#' * level} {text}")
        _emit_images(images, state)
        return

    bullet, item = _strip_bullet(text)
    if bullet or (class_name.startswith(LIST_CLASS_PREFIX) and text):
        nested = bullet in NESTED_BULLETS or class_name.endswith("2")
        indent = "  " if nested else ""
        placeholders = [_render_image(image, state) for image in images]
        state.pending_list.append(f"{indent}- {' '.join([item, *placeholders]).strip()}")
        return

    _flush_list(state)

    if text:
        if class_name.startswith(WARNING_CLASS):
            state.blocks.append(f"> **Внимание.** {text}")
        elif class_name.startswith(NOTE_CLASS):
            state.blocks.append(f"> **Примечание.** {text}")
        else:
            state.blocks.append(text)

    _emit_images(images, state)


def _strip_bullet(text: str) -> tuple[str, str]:
    if text.startswith(BULLET):
        return BULLET, text.lstrip(BULLET).strip()

    if text[:1] in NESTED_BULLETS and text[1:2].isupper():
        return text[0], text[1:].strip()

    return "", text


def _emit_images(images: list[HtmlElement], state: _State) -> None:
    for image in images:
        state.blocks.append(_render_image(image, state))


def _is_caption(paragraph: HtmlElement) -> bool:
    if paragraph.find(".//img") is not None:
        return False

    return any(
        (span.get("class") or "").startswith(CAPTION_SPAN_CLASS) for span in paragraph.iter("span")
    )


def _attach_caption(caption: str, state: _State) -> None:
    if not caption or not state.images:
        if caption:
            state.blocks.append(f"*{caption}*")
        return

    last = state.images[-1]
    updated = ImageRef(src=last.src, alt=last.alt, caption=caption)
    state.images[-1] = updated

    for index in reversed(range(len(state.blocks))):
        if state.blocks[index].startswith("[Рисунок:") and last.src in state.blocks[index]:
            state.blocks[index] = _image_placeholder(updated)
            return

    state.blocks.append(_image_placeholder(updated))


def _meaningful_alt(alt: str, src: str) -> str:
    stem = src.rsplit("/", 1)[-1].rsplit(".", 1)[0]

    return "" if alt.casefold() == stem.casefold() else alt


def _image_placeholder(image: ImageRef) -> str:
    label = image.caption or image.alt
    suffix = f" — {label}" if label else ""

    return f"[Рисунок: {image.src}{suffix}]"


def _render_image(element: HtmlElement, state: _State) -> str:
    src = element.get("src", "")
    image = ImageRef(
        src=src,
        alt=_meaningful_alt(normalize(element.get("alt", "")), src),
        caption="",
    )
    state.images.append(image)

    return _image_placeholder(image)


def _render_table(table: HtmlElement, state: _State) -> None:
    rows = [
        [cell for cell in row if isinstance(cell.tag, str) and cell.tag in {"td", "th"}]
        for row in table.iter("tr")
    ]
    rows = [row for row in rows if row]
    if not rows:
        return

    if _is_callout(rows):
        for cell in rows[0]:
            _render_children(cell, state)
            _flush(state)
        return

    width = max(len(row) for row in rows)
    has_header = any(cell.tag == "th" for row in rows for cell in row)

    rendered = [[_cell_text(cell, state) for cell in row] for row in rows]
    for row in rendered:
        row.extend([""] * (width - len(row)))

    header = rendered.pop(0) if has_header else [""] * width

    lines = [
        "| " + " | ".join(header) + " |",
        "| " + " | ".join(["---"] * width) + " |",
    ]
    lines.extend("| " + " | ".join(row) + " |" for row in rendered)

    state.blocks.append("\n".join(lines))


def _is_callout(rows: list[list[HtmlElement]]) -> bool:
    if len(rows) != 1 or len(rows[0]) < 2:
        return False

    return any(
        cell.findall(".//img") and not normalize(cell.text_content()) for cell in rows[0]
    )


def _cell_text(cell: HtmlElement, state: _State) -> str:
    parts = [_inline(cell)]
    parts.extend(_render_image(img, state) for img in cell.findall(".//img"))

    return " ".join(part for part in parts if part).replace("|", "\\|")


def _inline(element: HtmlElement) -> str:
    pieces: list[str] = []
    _collect_inline(element, pieces)

    return normalize("".join(pieces))


def _collect_inline(element: HtmlElement, pieces: list[str]) -> None:
    if element.text:
        pieces.append(element.text)

    for child in element:
        if not isinstance(child.tag, str):
            continue

        if child.tag in {"img", "br"}:
            pieces.append(" ")
        elif child.tag == "a":
            pieces.append(_render_link(child))
        elif child.tag == "span":
            inner: list[str] = []
            _collect_inline(child, inner)
            clean = _at_word_boundary(pieces) and not _next_char(child).isalnum()
            pieces.append(_wrap("".join(inner), _marker(child) if clean else ""))
        else:
            _collect_inline(child, pieces)

        if child.tail:
            pieces.append(child.tail)


def _render_link(link: HtmlElement) -> str:
    inner: list[str] = []
    _collect_inline(link, inner)

    raw = "".join(inner)
    text = normalize(raw)
    href = link.get("href", "")
    if not text:
        return raw

    body = f"[{text}]({href})" if href else text

    return _outer_space(raw, body)


def _next_char(element: HtmlElement) -> str:
    if element.tail:
        return str(element.tail)[:1]

    sibling = element.getnext()
    while sibling is not None:
        text = str(sibling.text_content())
        if text:
            return text[:1]
        sibling = sibling.getnext()

    return " "


def _at_word_boundary(pieces: list[str]) -> bool:
    for piece in reversed(pieces):
        if piece:
            return not piece[-1].isalnum()

    return True


def _wrap(raw: str, marker: str) -> str:
    text = raw.strip()
    if not text or not marker:
        return raw

    return _outer_space(raw, f"{marker}{text}{marker}")


def _outer_space(raw: str, body: str) -> str:
    lead = " " if raw[:1].isspace() or raw[:1] == "\xa0" else ""
    trail = " " if raw[-1:].isspace() or raw[-1:] == "\xa0" else ""

    return f"{lead}{body}{trail}"


def _marker(span: HtmlElement) -> str:
    style = span.get("style", "")
    if "font-weight: bold" in style:
        return "**"
    if "font-style: italic" in style:
        return "*"

    return ""


def _flush_list(state: _State) -> None:
    if state.pending_list:
        state.blocks.append("\n".join(state.pending_list))
        state.pending_list.clear()


def _flush_code(state: _State) -> None:
    if state.pending_code:
        body = "\n".join(state.pending_code)
        state.blocks.append(f"```\n{body}\n```")
        state.pending_code.clear()


def _flush(state: _State) -> None:
    _flush_list(state)
    _flush_code(state)
