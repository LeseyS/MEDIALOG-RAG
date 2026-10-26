SHELL := /bin/bash

ifneq (,$(wildcard .env))
include .env
export
endif

BIN_DIR := bin
IMAGE ?= medialog-rag:latest
MIGRATIONS_DIR := migrations
COMPOSE_DSN = postgres://$(POSTGRES_SUPERUSER):$(POSTGRES_SUPERPASSWORD)@postgres:5432/$(POSTGRES_DB_NAME)?sslmode=disable
MIGRATE = docker compose run --rm migrate -path=/migrations -database=$(COMPOSE_DSN)

.DEFAULT_GOAL := help

.PHONY: help env up down clean logs ps psql psql-rt psql-prep \
        migrate-up migrate-down migrate-version migrate-force migrate-create \
        build image run fmt vet test test-integration test-fixture test-seed test-fixture-run eval queries planfix-load users user-add user-reset user-disable user-enable lint tidy check release

help:
	@echo "Окружение"
	@echo "  make env              создать .env из .env.example"
	@echo "  make up               поднять Postgres, накатить миграции, выставить пароли ролям"
	@echo "  make down             остановить контейнеры, данные сохранить"
	@echo "  make clean            остановить контейнеры и УДАЛИТЬ том с данными"
	@echo "  make logs             логи Postgres"
	@echo "  make ps               состояние сервисов"
	@echo "  make psql             psql под суперпользователем"
	@echo "  make psql-rt          psql под ролью рантайма medialog_rt"
	@echo "  make psql-prep        psql под ролью индексатора medialog_prep"
	@echo
	@echo "Миграции — схема принадлежит этому репозиторию"
	@echo "  make migrate-up                накатить все"
	@echo "  make migrate-down              откатить одну"
	@echo "  make migrate-version           текущая версия"
	@echo "  make migrate-force v=N         снять dirty-состояние"
	@echo "  make migrate-create name=foo   создать пару файлов"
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
	@echo "  make test-fixture     пересобрать фикстуру из базы medialog"
	@echo "  make test-seed        залить фикстуру в базу medialog_test"
	@echo "  make test-fixture-run прогнать сюиту против фикстуры"
	@echo "  make queries          вопросы сотрудников из БД для пополнения eval"
	@echo "  make planfix-load file=$$HOME/planfix-data/summaries.jsonl  задачи Планфикса в схему planfix, векторы через сайдкар"
	@echo "  make lint             golangci-lint"
	@echo "  make tidy             go mod tidy"
	@echo "  make check            fmt + vet + test + lint"
	@echo "  make users            учётные записи; user-add|user-reset|user-disable|user-enable email=…"
	@echo "  make release v=1.2.3  тег v1.2.3 с актуального main: образ, релиз на GitHub, деплой"

env:
	@test -f .env && echo ".env уже существует, ничего не делаю" || { cp .env.example .env; echo ".env создан из .env.example"; }

up:
	docker compose up -d --wait postgres
	docker compose up migrate db-roles
	@echo "готово: Postgres на порту $(or $(POSTGRES_PORT),5432), миграции накачены, пароли ролям выставлены"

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

psql-prep:
	docker compose exec -e PGPASSWORD=$(POSTGRES_PREP_PASSWORD) postgres \
		psql -U medialog_prep -d $(POSTGRES_DB_NAME)

migrate-up:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down 1

migrate-version:
	$(MIGRATE) version

migrate-force:
	@test -n "$(v)" || { echo "укажите версию: make migrate-force v=7"; exit 1; }
	$(MIGRATE) force $(v)

migrate-create:
	@test -n "$(name)" || { echo "укажите имя: make migrate-create name=add_feedback"; exit 1; }
	docker run --rm -v "$(CURDIR)/$(MIGRATIONS_DIR):/migrations" migrate/migrate:v4.20.1 \
		create -ext sql -dir /migrations -seq $(name)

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
	./test/fixtures/dump.sh

test-seed:
	./test/fixtures/load.sh $(or $(db),medialog_test)

test-fixture-run:
	POSTGRES_DB_NAME=medialog_test go test -tags integration -count=1 ./test/...

queries:
	@docker compose exec -e PGPASSWORD=$(POSTGRES_PASSWORD) postgres \
		psql -qAt -U $(POSTGRES_USER) -d $(POSTGRES_DB_NAME) \
		-c "select query from queries group by query order by count(*) desc, min(id) limit $(or $(limit),100)"

planfix-load:
	@test -n "$(file)" || { echo "укажите файл: make planfix-load file=$$HOME/planfix-data/summaries.jsonl"; exit 1; }
	@POSTGRES_USER=medialog_prep POSTGRES_PASSWORD=$(POSTGRES_PREP_PASSWORD) go run ./planfix -file "$(file)"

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

release:
	@test -n "$(v)" || { echo "укажите версию: make release v=1.2.3"; exit 1; }
	./scripts/release.sh "$(v)"

ADMIN = POSTGRES_USER=medialog_prep POSTGRES_PASSWORD=$(POSTGRES_PREP_PASSWORD) LOGGER_LEVEL=warn LOGGER_LOKI_URL= LOGGER_PRETTY_CONSOLE=true go run ./admin

users:
	@$(ADMIN) list

user-add user-reset user-disable user-enable:
	@test -n "$(email)" || { echo "укажите почту: make $@ email=someone@clinic.ru"; exit 1; }
	@$(ADMIN) $(subst user-,,$@) -email "$(email)"
