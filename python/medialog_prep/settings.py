from __future__ import annotations

import os
from dataclasses import dataclass
from pathlib import Path

DEFAULT_SOURCE_DIR = "medialog_help"
DEFAULT_DATA_DIR = "data"
DEFAULT_CHM_FILE = "MEDIALOG.chm"


@dataclass(frozen=True)
class Settings:
    source_dir: Path
    data_dir: Path
    chm_file: str

    @classmethod
    def from_env(cls) -> Settings:
        return cls(
            source_dir=Path(os.environ.get("MEDIALOG_SOURCE_DIR", DEFAULT_SOURCE_DIR)),
            data_dir=Path(os.environ.get("MEDIALOG_DATA_DIR", DEFAULT_DATA_DIR)),
            chm_file=os.environ.get("MEDIALOG_CHM_FILE", DEFAULT_CHM_FILE),
        )
