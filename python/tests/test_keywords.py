from __future__ import annotations

from medialog_prep.chm.keywords import Keyword

EXPECTED_KEYWORDS = 1024


def test_keyword_count(keywords: tuple[Keyword, ...]) -> None:
    assert len(keywords) == EXPECTED_KEYWORDS


def test_keywords_are_decoded(keywords: tuple[Keyword, ...]) -> None:
    names = {k.name for k in keywords}

    assert "2D сканер" in names
    assert any(name.isascii() for name in names)


def test_keyword_targets_are_pages(keywords: tuple[Keyword, ...]) -> None:
    with_targets = [k for k in keywords if k.locals]

    assert with_targets
    assert all(local.endswith(".htm") for k in with_targets for local in k.locals)
