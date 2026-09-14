from __future__ import annotations

import functools
import os
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

    from tokenizers import Tokenizer

DEFAULT_MODEL = "BAAI/bge-m3"
TOKENIZER_FILE = "tokenizer.json"


def model_name() -> str:
    return os.environ.get("MEDIALOG_TOKENIZER_MODEL", DEFAULT_MODEL)


@functools.lru_cache(maxsize=4)
def _load(model: str) -> Tokenizer:
    from huggingface_hub import hf_hub_download
    from tokenizers import Tokenizer

    return Tokenizer.from_file(hf_hub_download(model, TOKENIZER_FILE))


def counter(model: str | None = None) -> Callable[[str], int]:
    tokenizer = _load(model or model_name())

    def count(text: str) -> int:
        return len(tokenizer.encode(text, add_special_tokens=False).ids)

    return count
