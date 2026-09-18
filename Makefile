SHELL := /bin/bash

ifneq (,$(wildcard .env))
include .env
export
endif

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/medialog?sslmode=disable
MIGRATIONS_DIR := python/migrations
BIN_DIR := bin

PYTHON_DIR := python
VENV := $(PYTHON_DIR)/.venv
PY := $(VENV)/bin/python
PYTHON311 ?= /opt/homebrew/bin/python3.11

COMPOSE_DSN := postgres://$(POSTGRES_SUPERUSER):$(POSTGRES_SUPERPASSWORD)@postgres:5432/$(POSTGRES_DB_NAME)?sslmode=disable
MIGRATE := docker compose run --rm migrate -path=/migrations -database=$(COMPOSE_DSN)

.DEFAULT_GOAL := help

.PHONY: help env up down clean logs ps psql psql-rt \
        migrate-up migrate-down migrate-reset migrate-version migrate-force migrate-create \
        build run fmt vet test test-integration test-fixture test-seed eval queries lint tidy check \
        py-venv py-lint py-test py-check py-inventory py-verify py-keywords py-breadcrumbs py-parse py-images py-chunk py-index py-index-force py-serve embedder-up embedder-down py-openapi

help:
	@echo "Окружение"
	@echo "  make env              создать .env из .env.example"
	@echo "  make up               поднять Postgres, накатить миграции, выставить пароли ролям"
	@echo "  make down             остановить контейнеры, данные сохранить"
	@echo "  make clean            остановить контейнеры и УДАЛИТЬ том с данными"
	@echo "  make logs             логи Postgres"
	@echo "  make ps               состояние сервисов"
	@echo "  make psql             psql под суперпользователем"
	@echo "  make psql-rt          psql под read-only ролью medialog_rt"
	@echo
	@echo "Миграции"
	@echo "  make migrate-up                накатить все"
	@echo "  make migrate-down              откатить одну"
	@echo "  make migrate-reset             откатить всё и накатить заново"
	@echo "  make migrate-version           текущая версия"
	@echo "  make migrate-force v=N         снять dirty-состояние"
	@echo "  make migrate-create name=foo   создать пару файлов"
	@echo
	@echo "Разработка"
	@echo "  make build            собрать бинарник в $(BIN_DIR)/"
	@echo "  make run             запустить приложение"
	@echo "  make fmt              gofmt -w"
	@echo "  make vet              go vet"
	@echo "  make test             go test"
	@echo "  make test-integration тесты против живой БД (нужен make up)"
	@echo "  make eval             метрики поиска, дописывает eval/results.csv"
	@echo "  make test-fixture     пересобрать фикстуру из живой базы"
	@echo "  make test-seed        залить фикстуру в базу medialog_test"
	@echo "  make queries          вопросы сотрудников из БД для пополнения eval"
	@echo "  make lint             golangci-lint"
	@echo "  make tidy             go mod tidy"
	@echo "  make check            fmt + vet + test + lint"
	@echo
	@echo "Подготовка данных (Python)"
	@echo "  make py-venv          создать .venv и поставить зависимости"
	@echo "  make py-lint          ruff + mypy"
	@echo "  make py-test          pytest"
	@echo "  make py-check         lint + test"
	@echo "  make py-inventory     сводка по каталогу исходников"
	@echo "  make py-verify        сверка breadcrumbs страниц с оглавлением"
	@echo "  make py-keywords      выгрузка keywords.jsonl"
	@echo "  make py-breadcrumbs   выгрузка breadcrumbs.jsonl"
	@echo "  make py-parse         CHM → sections.jsonl"
	@echo "  make py-images        копирование картинок + images.jsonl"
	@echo "  make py-chunk         разделы → chunks.jsonl"
	@echo "  make py-index         эмбеддинги + запись в Postgres"
	@echo "  make py-index-force   то же, игнорируя content_hash"
	@echo "  make py-serve         сервис эмбеддингов локально, порт 8081"
	@echo "  make embedder-up      сервис эмбеддингов в docker (CPU)"
	@echo "  make embedder-down    остановить только сервис эмбеддингов"
	@echo "  make py-openapi       перегенерировать python/openapi.json"

env:
	@test -f .env && echo ".env уже существует, ничего не делаю" || { cp .env.example .env; echo ".env создан из .env.example"; }

up:
	docker compose up -d --wait postgres
	docker compose up migrate db-roles
	@echo "готово: Postgres поднят, миграции накачены, пароли ролям выставлены"

down:
	docker compose down

clean:
	docker compose down -v
	rm -rf $(BIN_DIR)

logs:
	docker compose logs -f postgres

ps:
	docker compose ps

psql:
	docker compose exec -e PGPASSWORD=$(POSTGRES_SUPERPASSWORD) postgres \
		psql -U $(POSTGRES_SUPERUSER) -d $(POSTGRES_DB_NAME)

psql-rt:
	docker compose exec -e PGPASSWORD=$(POSTGRES_PASSWORD) postgres \
		psql -U $(POSTGRES_USER) -d $(POSTGRES_DB_NAME)

migrate-up:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down 1

migrate-reset:
	$(MIGRATE) down -all
	$(MIGRATE) up

migrate-version:
	$(MIGRATE) version

migrate-force:
	@test -n "$(v)" || { echo "укажите версию: make migrate-force v=1"; exit 1; }
	$(MIGRATE) force $(v)

migrate-create:
	@test -n "$(name)" || { echo "укажите имя: make migrate-create name=add_feedback"; exit 1; }
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

build:
	go build -o $(BIN_DIR)/medialog ./cmd

run:
	go run ./cmd

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./...

test-integration:
	go test -tags integration -count=1 ./test/...

eval:
	go run ./eval -label "$(label)" $(if $(misses),-misses,)

test-fixture:
	./test/fixtures/dump.sh

test-seed:
	./test/fixtures/load.sh $(or $(db),medialog_test)

queries:
	@docker compose exec -e PGPASSWORD=$(POSTGRES_PASSWORD) postgres \
		psql -qAt -U $(POSTGRES_USER) -d $(POSTGRES_DB_NAME) \
		-c "select query from queries group by query order by count(*) desc, min(id) limit $(or $(limit),100)"

lint:
	@command -v golangci-lint >/dev/null || { echo "golangci-lint не установлен: brew install golangci-lint"; exit 1; }
	golangci-lint run

tidy:
	go mod tidy

check:
	@out=$$(gofmt -l .); test -z "$$out" || { echo "не отформатировано:"; echo "$$out"; exit 1; }
	go vet ./...
	go test ./...
	@command -v golangci-lint >/dev/null && golangci-lint run || echo "golangci-lint не установлен, пропущен"

py-venv:
	$(PYTHON311) -m venv $(VENV)
	$(VENV)/bin/pip install --quiet --upgrade pip
	cd $(PYTHON_DIR) && .venv/bin/pip install --quiet -e '.[dev]'
	@echo "окружение готово: $(VENV)"

py-lint:
	cd $(PYTHON_DIR) && .venv/bin/ruff check .
	cd $(PYTHON_DIR) && .venv/bin/mypy

py-test:
	cd $(PYTHON_DIR) && .venv/bin/pytest -q

py-check: py-lint py-test

py-inventory:
	$(PY) -m medialog_prep.cli inventory

py-verify:
	$(PY) -m medialog_prep.cli verify

py-keywords:
	$(PY) -m medialog_prep.cli keywords

py-breadcrumbs:
	$(PY) -m medialog_prep.cli breadcrumbs

py-parse:
	$(PY) -m medialog_prep.cli parse

py-images:
	$(PY) -m medialog_prep.cli images

py-chunk:
	$(PY) -m medialog_prep.cli chunk

py-index:
	$(PY) -m medialog_prep.cli index

py-index-force:
	$(PY) -m medialog_prep.cli index --force

py-serve:
	$(PY) -m medialog_prep.service

embedder-up:
	docker compose --profile embedder up -d --build embedder

embedder-down:
	docker compose --profile embedder rm -sf embedder

py-openapi:
	$(PY) -m medialog_prep.service --openapi $(PYTHON_DIR)/openapi.json
