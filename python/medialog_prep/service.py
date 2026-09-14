from __future__ import annotations

import argparse
import json
import os
import sys
from contextlib import asynccontextmanager
from pathlib import Path
from typing import TYPE_CHECKING, Any, Protocol

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field, JsonValue

from medialog_prep.embedding import Embedder

if TYPE_CHECKING:
    from collections.abc import AsyncIterator, Sequence

MAX_TEXTS = 64
MAX_CHARS = 200_000

TITLE = "Medialog RAG — сервис эмбеддингов"
VERSION = "1.0.0"
OPENAPI_VERSION = "3.0.3"
DEFAULT_HOST = "0.0.0.0"
DEFAULT_PORT = 8081

DESCRIPTION = """
Считает векторные представления текста моделью `deepvk/USER-bge-m3`.

Та же модель и та же нормализация, которыми проиндексированы разделы справки,
поэтому вектор запроса сравним с векторами документов в Postgres.

Векторы нормализованы: длина каждого равна единице, скалярное произведение
двух векторов и есть их косинусная близость.
""".strip()

SAMPLE_TEXTS: list[JsonValue] = [
    "как настроить требования к сложности пароля",
    "куда нажать чтобы отменить запись на приём",
]


class SupportsEmbedding(Protocol):
    @property
    def model(self) -> str: ...

    @property
    def device(self) -> str: ...

    @property
    def dimension(self) -> int: ...

    def encode(self, texts: Sequence[str]) -> list[list[float]]: ...


class EmbedRequest(BaseModel):
    texts: list[str] = Field(
        min_length=1,
        max_length=MAX_TEXTS,
        description=f"От 1 до {MAX_TEXTS} непустых строк, суммарно не больше {MAX_CHARS} символов.",
        json_schema_extra={"example": SAMPLE_TEXTS},
    )


class EmbedResponse(BaseModel):
    model: str = Field(description="Имя модели, которой посчитаны векторы.")
    dimension: int = Field(description="Размерность вектора.")
    vectors: list[list[float]] = Field(
        description="По одному нормализованному вектору на каждый текст, в том же порядке."
    )


class HealthResponse(BaseModel):
    status: str = Field(description="Всегда ok, если сервис отвечает.")
    model: str = Field(description="Имя загруженной модели.")
    device: str = Field(description="Устройство инференса: cuda, mps или cpu.")
    dimension: int = Field(description="Размерность вектора.")


class ErrorResponse(BaseModel):
    detail: str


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

    app = FastAPI(
        title=TITLE,
        version=VERSION,
        description=DESCRIPTION,
        lifespan=lifespan,
        servers=[
            {"url": "http://localhost:8081", "description": "локальный запуск, make py-serve"},
            {"url": "http://localhost:8082", "description": "docker, make embedder-up"},
        ],
    )
    app.openapi_version = OPENAPI_VERSION

    @app.get(
        "/health",
        response_model=HealthResponse,
        summary="Состояние сервиса",
        description="Отвечает, какая модель загружена и на каком устройстве считается инференс.",
        tags=["служебное"],
    )
    def health() -> HealthResponse:
        return HealthResponse(
            status="ok",
            model=engine.model,
            device=engine.device,
            dimension=engine.dimension,
        )

    @app.post(
        "/embed",
        response_model=EmbedResponse,
        summary="Векторы для текстов",
        description=(
            "Возвращает по нормализованному вектору на каждый текст, в том же порядке. "
            "Пустые строки и превышение лимитов отклоняются."
        ),
        tags=["эмбеддинги"],
        responses={
            413: {"model": ErrorResponse, "description": "Суммарный размер текстов превышен"},
            422: {
                "model": ErrorResponse,
                "description": "Пустой батч, пустая строка или слишком много текстов",
            },
        },
    )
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


def spec() -> dict[str, Any]:
    return dict(create_app(_SpecStub()).openapi())


def write_spec(path: Path) -> int:
    path.parent.mkdir(parents=True, exist_ok=True)
    payload = json.dumps(spec(), ensure_ascii=False, indent=2) + "\n"
    path.write_text(payload, encoding="utf-8")

    return len(payload)


class _SpecStub:
    @property
    def model(self) -> str:
        return "deepvk/USER-bge-m3"

    @property
    def device(self) -> str:
        return "cpu"

    @property
    def dimension(self) -> int:
        return 1024

    def encode(self, texts: Sequence[str]) -> list[list[float]]:
        return [[] for _ in texts]


def main(argv: list[str] | None = None) -> None:
    parser = argparse.ArgumentParser(prog="medialog-prep-service")
    parser.add_argument("--openapi", type=Path)
    args = parser.parse_args(argv)

    if args.openapi is not None:
        written = write_spec(args.openapi)
        print(f"{written} байт → {args.openapi}")
        return

    import uvicorn

    uvicorn.run(
        create_app(),
        host=os.environ.get("MEDIALOG_SERVICE_HOST", DEFAULT_HOST),
        port=int(os.environ.get("MEDIALOG_SERVICE_PORT", str(DEFAULT_PORT))),
        log_level=os.environ.get("MEDIALOG_SERVICE_LOG_LEVEL", "info"),
    )


if __name__ == "__main__":
    main()
