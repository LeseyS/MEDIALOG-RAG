from __future__ import annotations

from pathlib import Path

import pytest

from medialog_prep.chm.keywords import Keyword, parse_keywords
from medialog_prep.chm.toc import TocNode, parse_toc
from medialog_prep.navigation import PageNav, resolve_all
from medialog_prep.source import SourceCatalog

TESTDATA = Path(__file__).parent / "testdata"


@pytest.fixture(scope="session")
def catalog() -> SourceCatalog:
    return SourceCatalog(TESTDATA)


@pytest.fixture(scope="session")
def toc(catalog: SourceCatalog) -> tuple[TocNode, ...]:
    return parse_toc(catalog.read_text(catalog.toc_file().path))


@pytest.fixture(scope="session")
def keywords(catalog: SourceCatalog) -> tuple[Keyword, ...]:
    return parse_keywords(catalog.read_text(catalog.index_file().path))


@pytest.fixture(scope="session")
def navs(catalog: SourceCatalog, toc: tuple[TocNode, ...]) -> list[PageNav]:
    return resolve_all(catalog, toc)
