from __future__ import annotations

from medialog_prep import inventory
from medialog_prep.source import SourceCatalog

EXPECTED_ORPHANS = (
    "admin_cards_dbdataservicemode_inout_otherdb.htm",
    "mediafin_serves.htm",
    "preparation_fales.htm",
)


def test_inventory_counts(catalog: SourceCatalog) -> None:
    result = inventory.build(catalog)

    assert result.pages == result.pages_with_markers
    assert result.toc_pages == 2365
    assert result.keywords == 1024
    assert result.version == "MEDIALOG_HELP_8108_15092025(V082025)"


def test_inventory_finds_orphans(catalog: SourceCatalog) -> None:
    result = inventory.build(catalog)

    assert result.orphans == EXPECTED_ORPHANS


def test_render_lists_every_orphan(catalog: SourceCatalog) -> None:
    text = inventory.render(inventory.build(catalog))

    for orphan in EXPECTED_ORPHANS:
        assert orphan in text
