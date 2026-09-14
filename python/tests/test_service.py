from __future__ import annotations

from typing import TYPE_CHECKING

import pytest
from fastapi.testclient import TestClient

from medialog_prep.service import MAX_TEXTS, create_app

if TYPE_CHECKING:
    from collections.abc import Sequence

DIMENSION = 4


class FakeEmbedder:
    def __init__(self) -> None:
        self.calls: list[list[str]] = []

    @property
    def model(self) -> str:
        return "fake/model"

    @property
    def device(self) -> str:
        return "cpu"

    @property
    def dimension(self) -> int:
        return DIMENSION

    def encode(self, texts: Sequence[str]) -> list[list[float]]:
        self.calls.append(list(texts))

        return [[float(len(text))] * DIMENSION for text in texts]


@pytest.fixture
def embedder() -> FakeEmbedder:
    return FakeEmbedder()


@pytest.fixture
def client(embedder: FakeEmbedder) -> TestClient:
    return TestClient(create_app(embedder))


def test_health_reports_model(client: TestClient) -> None:
    response = client.get("/health")

    assert response.status_code == 200
    assert response.json() == {
        "status": "ok",
        "model": "fake/model",
        "device": "cpu",
        "dimension": DIMENSION,
    }


def test_embed_returns_vector_per_text(client: TestClient, embedder: FakeEmbedder) -> None:
    response = client.post("/embed", json={"texts": ["один", "два слова"]})

    assert response.status_code == 200
    body = response.json()
    assert body["model"] == "fake/model"
    assert body["dimension"] == DIMENSION
    assert len(body["vectors"]) == 2
    assert all(len(vector) == DIMENSION for vector in body["vectors"])
    assert embedder.calls == [["один", "два слова"]]


def test_empty_batch_is_rejected(client: TestClient) -> None:
    assert client.post("/embed", json={"texts": []}).status_code == 422


def test_blank_text_is_rejected(client: TestClient) -> None:
    response = client.post("/embed", json={"texts": ["нормальный текст", "   "]})

    assert response.status_code == 422


def test_batch_size_is_capped(client: TestClient) -> None:
    response = client.post("/embed", json={"texts": ["текст"] * (MAX_TEXTS + 1)})

    assert response.status_code == 422


def test_oversized_payload_is_rejected(client: TestClient) -> None:
    response = client.post("/embed", json={"texts": ["я" * 200_001]})

    assert response.status_code == 413


def test_model_is_not_loaded_without_request(embedder: FakeEmbedder) -> None:
    create_app(embedder)

    assert embedder.calls == []
