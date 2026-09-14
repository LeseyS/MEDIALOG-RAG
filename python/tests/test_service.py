from __future__ import annotations

from pathlib import Path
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


def test_spec_is_openapi_30_for_postman() -> None:
    from medialog_prep.service import OPENAPI_VERSION, spec

    document = spec()

    assert document["openapi"] == OPENAPI_VERSION
    assert document["openapi"].startswith("3.0")


def test_spec_describes_both_endpoints() -> None:
    from medialog_prep.service import spec

    paths = spec()["paths"]

    assert sorted(paths) == ["/embed", "/health"]
    assert sorted(paths["/embed"]["post"]["responses"]) == ["200", "413", "422"]


def test_spec_carries_servers_and_example() -> None:
    from medialog_prep.service import SAMPLE_TEXTS, spec

    document = spec()
    texts = document["components"]["schemas"]["EmbedRequest"]["properties"]["texts"]

    assert [server["url"] for server in document["servers"]] == [
        "http://localhost:8081",
        "http://localhost:8082",
    ]
    assert texts["example"] == SAMPLE_TEXTS


def test_spec_has_no_openapi_31_constructs() -> None:
    from medialog_prep.service import spec

    def walk(node: object) -> list[str]:
        found: list[str] = []
        if isinstance(node, dict):
            if isinstance(node.get("type"), list):
                found.append("type as list")
            if isinstance(node.get("exclusiveMinimum"), (int, float)):
                found.append("numeric exclusiveMinimum")
            if "const" in node:
                found.append("const")
            for value in node.values():
                found.extend(walk(value))
        elif isinstance(node, list):
            for value in node:
                found.extend(walk(value))
        return found

    assert walk(spec()) == []


def test_written_spec_matches_generated(tmp_path: Path) -> None:
    import json

    from medialog_prep.service import spec, write_spec

    target = tmp_path / "nested" / "openapi.json"
    write_spec(target)

    assert json.loads(target.read_text(encoding="utf-8")) == spec()
