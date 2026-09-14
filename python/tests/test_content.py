from __future__ import annotations

from pathlib import Path

from lxml import html as lxml_html

from medialog_prep.chm.content import Content, to_content
from medialog_prep.source import SOURCE_ENCODING, FileKind, SourceCatalog, content_zone


def convert(catalog: SourceCatalog, name: str) -> Content:
    return to_content(content_zone(catalog.read_bytes(Path(name))).decode(SOURCE_ENCODING))


def test_headings_restored_from_paragraph_class(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "access_rights_and_users_password.htm").markdown

    assert "#### Глубина истории изменения паролей" in markdown
    assert "#### Требования к надежности пароля" in markdown


def test_warning_becomes_blockquote(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "access_rights_and_users_password.htm").markdown

    assert "> **Внимание.** Системные параметры данной группы" in markdown


def test_bullet_paragraphs_become_list(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "access_rights_and_users_actionlog.htm").markdown
    items = [line for line in markdown.splitlines() if line.startswith("- ")]

    assert len(items) > 5
    assert "·" not in markdown


def test_table_survives_as_markdown(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "access_rights_and_users_actionlog.htm").markdown

    assert "| KRN_SYS_ACTION_TRACE_ID | ID записи |" in markdown
    assert "| --- | --- |" in markdown


def test_caption_attaches_to_image(catalog: SourceCatalog) -> None:
    content = convert(catalog, "access_rights_and_users_actionlog.htm")
    image = content.images[0]

    assert image.src == "admin_users_27.png"
    assert image.caption == "Рисунок 10.45. Протоколирование действий"
    assert f"[Рисунок: {image.src} — {image.caption}]" in content.markdown


def test_links_are_preserved(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "access_rights_and_users_password.htm").markdown

    assert "[интеграции с Active Directory](admin_start_ad.htm)" in markdown


def test_spacing_between_adjacent_spans(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "access_rights_and_users_password.htm").markdown

    assert "Начиная с версии МИС МЕДИАЛОГ" in markdown
    assert "Системный параметр **SYS_PASSWORD_HISTORY** позволяет" in markdown


def test_paragraph_with_caption_span_and_image_keeps_both(catalog: SourceCatalog) -> None:
    content = convert(catalog, "callcenter_license.htm")

    assert len(content.images) == 2
    assert "включено в стандартный набор тарифного плана" in content.markdown


def test_no_image_is_lost(catalog: SourceCatalog) -> None:
    for page in catalog.of_kind(FileKind.PAGE):
        zone = content_zone(catalog.read_bytes(page.path)).decode(SOURCE_ENCODING)
        root = lxml_html.fragment_fromstring(zone, create_parent="div")

        assert len(to_content(zone).images) == len(list(root.iter("img"))), page.path


def test_no_page_converts_to_empty_markdown(catalog: SourceCatalog) -> None:
    for page in catalog.of_kind(FileKind.PAGE):
        zone = content_zone(catalog.read_bytes(page.path)).decode(SOURCE_ENCODING)

        assert to_content(zone).markdown.strip(), page.path


def test_navigation_markup_does_not_leak(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "access_rights_and_users_password.htm").markdown

    assert "Навигация:" not in markdown
    assert "btn_prev_n.gif" not in markdown


def test_alt_repeating_filename_is_not_a_caption(catalog: SourceCatalog) -> None:
    content = convert(catalog, "callcenter_license.htm")

    assert [image.src for image in content.images] == ["yes.png", "no.png"]
    assert all(not image.alt and not image.caption for image in content.images)
    assert "[Рисунок: yes.png]" in content.markdown
    assert "— yes]" not in content.markdown


def test_nested_bullet_letter_is_stripped(catalog: SourceCatalog) -> None:
    markdown = convert(catalog, "admin_concept_access.htm").markdown
    items = [line for line in markdown.splitlines() if line.lstrip().startswith("- ")]

    assert not any(line.lstrip().startswith("- o") for line in items)
