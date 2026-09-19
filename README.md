# MEDIALOG-RAG

Поиск по документации МИС Медиалог и ответы на её основе. Этот репозиторий — рантайм:
HTTP API, поиск, обращение к LLM, метрики качества.

Подготовка данных живёт отдельно, в репозитории `MIS-RAG-PREP`: разбор CHM, чанкинг,
эмбеддинги, миграции и сервис `/embed`. Оба работают с одной базой Postgres.

Контракт API: [openapi.yaml](openapi.yaml) — импортируется в Postman и Insomnia как есть.

## Что нужно, чтобы поднять

Три процесса, два из них не отсюда:

| | откуда | зачем |
|---|---|---|
| Postgres с данными | `MIS-RAG-PREP`: `make up`, порт 5432 | разделы, чанки, векторы |
| сайдкар эмбеддингов, порт 8081 | `MIS-RAG-PREP`: `make serve` | вектор вопроса |
| это приложение, порт 8080 | `make run` | API |

Без сайдкара сервис работает: поиск деградирует до полнотекстового по словам.
Без Postgres отвечать нечем.

```bash
make env                 # .env из .env.example
make run                 # API на 8080, база берётся из MIS-RAG-PREP
```

`make up` здесь поднимает **отдельный** Postgres на 5433 — он нужен только тестам,
боевых данных в нём нет.

Базу наполняет `MIS-RAG-PREP` — здесь нет ни миграций, ни индексатора.
Для разработки без полного корпуса есть фикстура на 40 разделов:

```bash
make up                 # тестовый Postgres на 5433
make test-seed          # база medialog_test из test/fixtures
make test-fixture-run   # сюита против фикстуры
```

## Вход

Все ручки, кроме регистрации, входа, выхода и `/health`, требуют сессию — куку `session`,
HttpOnly. Без неё приходит 401 и `{"error": "unauthorized"}`.

```bash
curl -c jar -X POST localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email": "ivanov@clinic.ru", "password": "длинный пароль"}'

curl -b jar localhost:8080/api/v1/auth/me      # {"email":"ivanov@clinic.ru"}
```

Домен почты ограничивается `AUTH_ALLOWED_EMAIL_DOMAINS`; пустое значение разрешает любой.
Минимальная длина пароля — `AUTH_MIN_PASSWORD_LENGTH`, по умолчанию 10.

Тексты ошибок, на которые можно ветвиться: `invalid credentials`, `email already registered`,
`email domain not allowed`, `password too short`, `too many attempts`, `unauthorized`.

Вход не различает несуществующую почту и неверный пароль — в обоих случаях
`invalid credentials`. После `AUTH_MAX_LOGIN_ATTEMPTS` неудач подряд по одной почте
вход блокируется на `AUTH_LOGIN_WINDOW`, ответ 429.

## Три ручки

Полное описание полей, коды ошибок и примеры — в [openapi.yaml](openapi.yaml).
Здесь — то, что важно знать фронтенду до того, как он начнёт гадать.

### Поиск

```bash
curl -X POST localhost:8080/api/v1/search \
  -H 'Content-Type: application/json' \
  -d '{"query": "как настроить сетку расписания", "top_k": 5}'
```

```json
{
  "sections": [
    {
      "key": "planning_making_elements_pl",
      "title": "Настройка сетки расписания",
      "breadcrumbs": ["МОДУЛЬ \"РАСПИСАНИЕ\"", "НАСТРОЙКИ РАСПИСАНИЯ", "Элементы расписания"],
      "markdown": "…текст раздела целиком…",
      "chm_link": "ms-its:MEDIALOG.chm::/planning_making_elements_pl.htm",
      "score": 0.01639344262295082,
      "images": [
        {"id": 12087, "url": "/api/v1/images/12087", "caption": "Рисунок 5.22. Задание сетки расписания"}
      ]
    }
  ]
}
```

**Порядок — это релевантность**, не сортировать. `score` сравнивать можно только внутри
одной выдачи: это вес RRF, `1/(60 + место)`, у первого всегда `0.0164`.

`markdown` — полный текст раздела, бывает и 30 килобайт. Показывать раскрывающимся блоком,
а не целиком в списке.

`chm_link` открывает раздел в родной справке на Windows-клиенте. На других платформах
ссылка не сработает — либо прятать, либо показывать как «открыть в справке» и не обещать
лишнего.

### Ответ

```bash
curl -X POST localhost:8080/api/v1/answer \
  -H 'Content-Type: application/json' \
  -d '{"query": "как настроить сетку расписания", "top_k": 5}'
```

```json
{
  "answer": "Чтобы настроить сетку расписания:\n\n1. Перейдите в раздел…",
  "model": "deepseek/deepseek-v4-flash-0731",
  "degraded": false,
  "usage": {"prompt_tokens": 4098, "completion_tokens": 347},
  "sections": [ … то же, что в поиске … ]
}
```

**Главное поле — `degraded`.** Если `true`, поля `answer` пустое, но `sections` на месте:
показывайте список разделов без блока ответа. Причина в `reason`:

| reason | что случилось | что показать |
|---|---|---|
| `llm disabled` | ответы выключены в конфигурации | просто разделы, без объяснений |
| `llm unavailable` | модель не ответила | разделы плюс «ответ сейчас недоступен» |
| `nothing found` | поиск ничего не нашёл | «ничего не нашлось», предложить переформулировать |

Код ответа при этом **200**, а не ошибка. Ветка «нет ответа» — штатный режим, а не сбой.

`answer` — markdown: заголовки, нумерованные списки, `**жирный**`, в конце список
использованных разделов. Рендерить как markdown, иначе пользователь увидит звёздочки.

Ответ занимает 5–15 секунд: столько думает модель. Поиск без ответа укладывается
в полсекунды, поэтому имеет смысл сначала показать разделы через `/search`,
а ответ подгружать вторым запросом.

### Картинки

```
GET /api/v1/images/12087
```

Ссылку брать из `images[].url`, самостоятельно не собирать. Отдаётся PNG, JPEG или GIF
с `Cache-Control` на сутки. Несуществующий идентификатор — 404 с телом
`{"error": "image not found"}`.

## История

```
GET /api/v1/history?limit=50   → {"items": [{query_id, query, created_at, degraded, answer?, reason?}]}
GET /api/v1/history/{query_id} → один элемент
```

Только вопросы, заданные через `/answer`, только свои, новые сверху. Поле `answer`
приходит, лишь когда сервис настроен хранить тексты ответов (`SEARCH_STORE_ANSWERS=true`);
по умолчанию его нет, и интерфейс показывает вопрос с кнопкой «Спросить снова».

Чужой `query_id` даёт 404, а не 403 — чтобы перебором нельзя было узнать, какие вопросы
существуют.

## Ошибки

Тело всегда одинаковое: `{"error": "короткий английский текст"}`. Тексты стабильны,
на них можно ветвиться.

| код | когда |
|---|---|
| 400 | `empty query`, `malformed json`, `top_k is above the candidate limit`, `invalid image id` |
| 404 | `image not found` |
| 500 | `search failed`, `image lookup failed` — база недоступна |

## CORS

По умолчанию выключен, и браузер с другого origin получит отказ. Разрешённые адреса
задаются через `CORS_ALLOWED_ORIGINS` в `.env`, список через запятую:

```
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

Разрешены `GET`, `POST`, `OPTIONS` и заголовки `Accept`, `Content-Type`.
Куки не используются, `credentials: 'include'` не нужен.

## Состояние сервиса

```bash
curl localhost:8080/api/v1/health
```

```json
{"status": "ok", "postgres": {"ok": true}, "embedder": {"ok": true},
 "model": "deepvk/USER-bge-m3", "device": "mps", "dimension": 1024}
```

`ok` — живы обе зависимости. `degraded` — нет сайдкара, поиск работает по словам,
код по-прежнему 200. `down` — нет базы, код 503.

`/live` и `/ready` отвечают всегда и зависимости не проверяют — это проверки процесса.

## Персональные данные

Вопросы сотрудников пишутся в локальный лог и в таблицу `queries`: они нужны, чтобы
заменить синтетический набор для метрик настоящими вопросами. В вопросе может оказаться
фамилия пациента, поэтому логи и базу наружу не отдавать. Выключается флагами
`SEARCH_LOG_QUERIES=false` и `SEARCH_STORE_QUERIES=false`.

Наружу уходит единственный вызов — в OpenRouter за ответом, под флагом `LLM_ENABLED`.

## Разработка

```bash
make check             # gofmt, go vet, go test, golangci-lint
make test-integration  # тесты против живой БД
make eval              # метрики поиска, дописывает eval/results.csv
make queries           # вопросы сотрудников из БД
```

Техническое задание на веб-интерфейс — в [docs/frontend.md](docs/frontend.md).

Правила, которые нельзя нарушать, — в [CLAUDE.md](CLAUDE.md). План и обоснование
решений — в [PLAN.md](PLAN.md).
