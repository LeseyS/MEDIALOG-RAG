from __future__ import annotations

import argparse
import sys
from pathlib import Path

from medialog_prep import images, inventory, jsonl, navigation, sections
from medialog_prep.chm.keywords import parse_keywords
from medialog_prep.chm.toc import parse_toc
from medialog_prep.settings import Settings
from medialog_prep.source import SourceCatalog

PROCESSED_DIR = "processed"
KEYWORDS_FILE = "keywords.jsonl"
BREADCRUMBS_FILE = "breadcrumbs.jsonl"
SECTIONS_FILE = "sections.jsonl"
IMAGES_FILE = "images.jsonl"


def main(argv: list[str] | None = None) -> int:
    settings = Settings.from_env()

    parser = argparse.ArgumentParser(prog="medialog-prep")
    parser.add_argument("--source", type=Path, default=settings.source_dir)
    parser.add_argument("--data", type=Path, default=settings.data_dir)

    subparsers = parser.add_subparsers(dest="command", required=True)
    subparsers.add_parser("inventory")
    subparsers.add_parser("verify")
    subparsers.add_parser("keywords")
    subparsers.add_parser("breadcrumbs")
    subparsers.add_parser("parse")
    subparsers.add_parser("images")

    args = parser.parse_args(argv)

    try:
        catalog = SourceCatalog(args.source)
    except (NotADirectoryError, FileNotFoundError, ValueError) as err:
        print(f"error: {err}", file=sys.stderr)
        return 1

    processed = Path(args.data) / PROCESSED_DIR

    if args.command == "inventory":
        print(inventory.render(inventory.build(catalog)))
        return 0

    toc = parse_toc(catalog.read_text(catalog.toc_file().path))

    if args.command == "verify":
        navs = navigation.resolve_all(catalog, toc)
        print(navigation.render(navigation.build_report(navs)))
        return 0

    if args.command == "keywords":
        keywords = parse_keywords(catalog.read_text(catalog.index_file().path))
        rows = ({"name": k.name, "locals": list(k.locals)} for k in keywords)
        written = jsonl.write(processed / KEYWORDS_FILE, rows)
        print(f"{written} → {processed / KEYWORDS_FILE}")
        return 0

    if args.command == "parse":
        version = catalog.toc_file().path.stem
        built = sections.build(catalog, toc, version, settings.chm_file)
        written = jsonl.write(processed / SECTIONS_FILE, (sections.to_row(s) for s in built))
        print(f"{written} → {processed / SECTIONS_FILE}")
        return 0

    if args.command == "images":
        version = catalog.toc_file().path.stem
        built = sections.build(catalog, toc, version, settings.chm_file)
        records = list(images.collect(built))

        result = images.copy_files(
            catalog,
            (record.image_key for record in records),
            Path(args.data) / images.IMAGES_DIR,
        )
        written = jsonl.write(processed / IMAGES_FILE, (images.to_row(r) for r in records))

        unique = len({record.image_key for record in records})
        print(f"ссылок {written}, уникальных картинок {unique}")
        print(f"скопировано {result.copied}, пропущено без изменений {result.skipped}")
        if result.missing:
            print(f"нет файла для {len(result.missing)}: {', '.join(result.missing[:5])}")
            return 1
        print(f"{written} → {processed / IMAGES_FILE}")
        return 0

    if args.command == "breadcrumbs":
        navs = navigation.resolve_all(catalog, toc)
        written = jsonl.write(processed / BREADCRUMBS_FILE, navigation.to_rows(navs))
        print(f"{written} → {processed / BREADCRUMBS_FILE}")
        return 0

    return 1


if __name__ == "__main__":
    sys.exit(main())
