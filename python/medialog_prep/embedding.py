from __future__ import annotations

import functools
import os
from dataclasses import dataclass
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Sequence

    from sentence_transformers import SentenceTransformer

DEFAULT_MODEL = "deepvk/USER-bge-m3"
DEFAULT_DIMENSION = 1024
DEFAULT_BATCH_SIZE = 16


def model_name() -> str:
    return os.environ.get("MEDIALOG_EMBEDDING_MODEL", DEFAULT_MODEL)


def batch_size() -> int:
    return int(os.environ.get("MEDIALOG_EMBEDDING_BATCH", DEFAULT_BATCH_SIZE))


def device_name() -> str | None:
    return os.environ.get("MEDIALOG_EMBEDDING_DEVICE") or None


def pick_device() -> str:
    import torch

    if torch.cuda.is_available():
        return "cuda"
    if torch.backends.mps.is_available():
        return "mps"

    return "cpu"


@functools.lru_cache(maxsize=2)
def _load(model: str, device: str) -> SentenceTransformer:
    from sentence_transformers import SentenceTransformer

    return SentenceTransformer(model, device=device)


@dataclass(frozen=True)
class Embedder:
    model: str
    device: str
    batch: int

    @classmethod
    def from_env(cls) -> Embedder:
        return cls(
            model=model_name(),
            device=device_name() or pick_device(),
            batch=batch_size(),
        )

    @property
    def dimension(self) -> int:
        model = _load(self.model, self.device)
        read = getattr(model, "get_embedding_dimension", model.get_sentence_embedding_dimension)
        reported = read()

        return DEFAULT_DIMENSION if reported is None else int(reported)

    def encode(self, texts: Sequence[str]) -> list[list[float]]:
        if not texts:
            return []

        vectors = _load(self.model, self.device).encode(
            list(texts),
            batch_size=self.batch,
            normalize_embeddings=True,
            show_progress_bar=False,
            convert_to_numpy=True,
        )

        return [[float(value) for value in vector] for vector in vectors]
