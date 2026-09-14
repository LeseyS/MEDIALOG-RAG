from __future__ import annotations

import os
import sys
from contextlib import asynccontextmanager
from typing import TYPE_CHECKING, Protocol

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

from medialog_prep.embedding import Embedder

if TYPE_CHECKING:
    from collections.abc import AsyncIterator, Sequence

MAX_TEXTS = 64
MAX_CHARS = 200_000

TITLE = "medialog-prep embeddings"
DEFAULT_HOST = "0.0.0.0"
DEFAULT_PORT = 8081


class SupportsEmbedding(Protocol):
    @property
    def model(self) -> str: ...

    @property
    def device(self) -> str: ...

    @property
    def dimension(self) -> int: ...

    def encode(self, texts: Sequence[str]) -> list[list[float]]: ...


class EmbedRequest(BaseModel):
    texts: list[str] = Field(min_length=1, max_length=MAX_TEXTS)


class EmbedResponse(BaseModel):
    model: str
    dimension: int
    vectors: list[list[float]]


class HealthResponse(BaseModel):
    status: str
    model: str
    device: str
    dimension: int


def warm_on_start() -> bool:
    return os.environ.get("MEDIALOG_SERVICE_WARM", "1") != "0"


def create_app(embedder: SupportsEmbedding | None = None) -> FastAPI:
    engine: SupportsEmbedding = Embedder.from_env() if embedder is None else embedder

    @asynccontextmanager
    async def lifespan(_: FastAPI) -> AsyncIterator[None]:
        if warm_on_start():
            ready = f"{engine.model} on {engine.device}, dimension {engine.dimension}"
            print(ready, file=sys.stderr, flush=True)
        yield

    app = FastAPI(title=TITLE, lifespan=lifespan)

    @app.get("/health", response_model=HealthResponse)
    def health() -> HealthResponse:
        return HealthResponse(
            status="ok",
            model=engine.model,
            device=engine.device,
            dimension=engine.dimension,
        )

    @app.post("/embed", response_model=EmbedResponse)
    def embed(request: EmbedRequest) -> EmbedResponse:
        if sum(len(text) for text in request.texts) > MAX_CHARS:
            raise HTTPException(status_code=413, detail="payload too large")

        if any(not text.strip() for text in request.texts):
            raise HTTPException(status_code=422, detail="blank text is not allowed")

        return EmbedResponse(
            model=engine.model,
            dimension=engine.dimension,
            vectors=engine.encode(request.texts),
        )

    return app


def main() -> None:
    import uvicorn

    uvicorn.run(
        create_app(),
        host=os.environ.get("MEDIALOG_SERVICE_HOST", DEFAULT_HOST),
        port=int(os.environ.get("MEDIALOG_SERVICE_PORT", str(DEFAULT_PORT))),
        log_level=os.environ.get("MEDIALOG_SERVICE_LOG_LEVEL", "info"),
    )


if __name__ == "__main__":
    main()
