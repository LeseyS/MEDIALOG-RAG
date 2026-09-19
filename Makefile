SHELL := /bin/bash

ifneq (,$(wildcard .env))
include .env
export
endif

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/medialog?sslmode=disable
BIN_DIR := bin
IMAGE ?= medialog-rag:latest
POSTGRES_TEST_PORT ?= 5433

.DEFAULT_GOAL := help

.PHONY: help env up down clean logs ps psql psql-rt \
        build image run fmt vet test test-integration test-fixture test-seed test-fixture-run eval queries lint tidy check

help:
	@echo "Окружение"
	@echo "  make env              создать .env из .env.example"
	@echo "  make up               поднять Postgres для тестов на порту $(POSTGRES_TEST_PORT)"
	@echo "  make down             остановить контейнеры, данные сохранить"
	@echo "  make clean            остановить контейнеры и УДАЛИТЬ том с данными"
	@echo "  make logs             логи Postgres"
	@echo "  make ps               состояние сервисов"
	@echo "  make psql             psql под суперпользователем"
	@echo "  make psql-rt          psql под read-only ролью medialog_rt"
	@echo
	@echo "Разработка"
	@echo "  make build            собрать бинарник в $(BIN_DIR)/"
	@echo "  make image            собрать docker-образ $(IMAGE)"
	@echo "  make run             запустить приложение"
	@echo "  make fmt              gofmt -w"
	@echo "  make vet              go vet"
	@echo "  make test             go test"
	@echo "  make test-integration тесты против живой БД (нужен make up)"
	@echo "  make eval             метрики поиска, дописывает eval/results.csv"
	@echo "  make test-fixture     пересобрать фикстуру из живой базы"
	@echo "  make test-seed        залить фикстуру в базу medialog_test"
	@echo "  make test-fixture-run прогнать сюиту против фикстуры"
	@echo "  make queries          вопросы сотрудников из БД для пополнения eval"
	@echo "  make lint             golangci-lint"
	@echo "  make tidy             go mod tidy"
	@echo "  make check            fmt + vet + test + lint"

env:
	@test -f .env && echo ".env уже существует, ничего не делаю" || { cp .env.example .env; echo ".env создан из .env.example"; }

up:
	docker compose up -d --wait postgres
	@echo "готово: тестовый Postgres на порту $(POSTGRES_TEST_PORT). Полная база — в MIS-RAG-PREP на 5432"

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

build:
	go build -o $(BIN_DIR)/medialog ./cmd

image:
	docker build -t $(IMAGE) .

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
	POSTGRES_COMPOSE_DIR=$(or $(from),../MIS-RAG-PREP) ./test/fixtures/dump.sh

test-seed:
	./test/fixtures/load.sh $(or $(db),medialog_test)

test-fixture-run:
	POSTGRES_PORT=$(POSTGRES_TEST_PORT) POSTGRES_DB_NAME=medialog_test go test -tags integration -count=1 ./test/...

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
