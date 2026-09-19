# Развёртывание

Один `docker compose` на всю систему: Postgres, миграции, сайдкар эмбеддингов,
API и веб-интерфейс. Наружу смотрит только nginx.

## Раскладка на сервере

Три репозитория лежат рядом, compose собирает образы из соседних каталогов:

```
/opt/medialog/
  MEDIALOG-RAG/deploy/     ← отсюда запускается всё
  MIS-RAG-PREP/            ← миграции и образ сайдкара
  MEDIALOG-RAG-FRONT/      ← образ веб-интерфейса
```

Данные справки лежат отдельно от репозиториев, в `HELP_DATA_DIR`:

```
/srv/medialog/
  images/   картинки, 176 МБ
  help/     исходные страницы CHM, 222 МБ
```

Нужен Docker с плагином compose. Ничего больше: ни Go, ни Python, ни Node —
все три образа собираются в контейнерах.

## Сервисы

| сервис | образ | порт |
|---|---|---|
| `postgres` | pgvector/pgvector:pg16 | `127.0.0.1:5432`, только для psql |
| `migrate` | migrate/migrate | разовый, накатывает схему из `MIS-RAG-PREP/migrations` |
| `db-roles` | pgvector/pgvector:pg16 | разовый, выставляет пароли ролям |
| `embedder` | собирается из `MIS-RAG-PREP` | внутренний, 8081 |
| `api` | собирается из `MEDIALOG-RAG` | внутренний, 8080 |
| `web` | собирается из `MEDIALOG-RAG-FRONT` | `${WEB_PORT}` наружу |

Публикуется ровно один порт. Postgres привязан к петле специально: на линуксе
docker пишет правила в iptables мимо ufw, и `5432:5432` открыл бы базу в сеть
при формально закрытом фаерволе.

## Первый запуск

```bash
cd /opt/medialog
git clone https://github.com/LeseyS/MEDIALOG-RAG.git
git clone https://github.com/LeseyS/MIS-RAG-PREP.git
git clone https://github.com/LeseyS/MEDIALOG-RAG-FRONT.git

cd MEDIALOG-RAG/deploy
cp .env.example .env
```

В `.env` задать три пароля и ключ OpenRouter. Пустые пароли compose не пропустит:
без них он останавливается с внятной ошибкой, а не поднимает базу с `postgres/postgres`.

Затем данные — их на сервере не считают, они приезжают готовыми, см. следующий раздел.

```bash
docker compose up -d
```

Первый старт долгий: `embedder` тянет модель с HuggingFace в том `models`,
это около двух гигабайт и несколько минут. Healthcheck поэтому ждёт 300 секунд.
**Если у сервера нет выхода в интернет — модель надо положить в том заранее,**
иначе сайдкар не поднимется никогда, а поиск молча деградирует до полнотекстового.

Проверка:

```bash
curl -s localhost:${WEB_PORT}/api/v1/health
docker compose ps
```

`status: ok` означает, что живы и база, и сайдкар. `degraded` — сайдкар недоступен,
поиск работает по словам. `down` — нет базы.

## Перенос данных

Индексировать на сервере нечем и незачем: пайплайн требует Python с torch,
исходников CHM и часов процессорного времени. База собирается на машине разработки,
на сервер уезжает результат.

С машины, где поднят `MIS-RAG-PREP`:

```bash
docker compose exec -T postgres pg_dump -U postgres -d medialog \
  --data-only -t sections -t chunks -t images | gzip > medialog-data.sql.gz
```

Около 49 МБ в сжатом виде. Дамп берётся только с данными: схему на сервере
создаёт `migrate`, и версия в `schema_migrations` должна остаться его собственной.
Генерируемая колонка `chunks.tsv` в дамп не попадает и пересчитывается при заливке,
а значения последовательностей `pg_dump` дописывает сам — после заливки `id`
продолжатся с нужного места.

```bash
rsync -a --delete MIS-RAG-PREP/data/images/    server:/srv/medialog/images/
rsync -a --delete MIS-RAG-PREP/medialog_help/  server:/srv/medialog/help/
scp medialog-data.sql.gz server:/tmp/
```

На сервере, после того как отработали `migrate` и `db-roles`:

```bash
chmod -R a+rX /srv/medialog
gunzip -c /tmp/medialog-data.sql.gz | docker compose exec -T postgres \
  psql -U postgres -d medialog -v ON_ERROR_STOP=1
```

`chmod` обязателен: контейнер API работает от uid 10001, и каталоги с правами
`700` от root он просто не прочитает — картинки и страницы справки отдаваться
перестанут, а поиск при этом будет работать.

Заливка рассчитана на пустые таблицы. Повторная переиндексация — это `TRUNCATE`
трёх таблиц и новый дамп, а не накат поверх.

## Обновление

```bash
cd /opt/medialog/MEDIALOG-RAG && git pull
cd ../MIS-RAG-PREP && git pull
cd ../MEDIALOG-RAG-FRONT && git pull
cd ../MEDIALOG-RAG/deploy && docker compose up -d --build
```

`migrate` отрабатывает при каждом старте и на неизменной схеме ничего не делает.
Новая миграция приезжает вместе с `git pull` в prep и накатывается сама.

## Резервное копирование

Дамп справки лежит на машине разработки и восстанавливается оттуда, а вот
`users`, `sessions`, `queries` и `feedback` рождаются в рантайме, и взять их
больше неоткуда:

```bash
docker compose exec -T postgres pg_dump -U postgres -d medialog \
  --data-only -t users -t sessions -t queries -t feedback | gzip > runtime-$(date +%F).sql.gz
```

В `queries` лежат вопросы сотрудников, то есть потенциально персональные данные.
Бэкап хранить там же, где и саму базу, наружу не отправлять.

## Что ещё не закрыто

- **TLS нет.** `AUTH_COOKIE_SECURE=false`, куки сессий ходят по http. Пока сервис
  живёт внутри сети клиники, это решение владельца; при выносе наружу нужен
  терминатор и `AUTH_COOKIE_SECURE=true`.
- **Страницы справки и CSP.** Заголовок `script-src 'self'` у веб-интерфейса
  запрещает инлайновые скрипты, а страницы CHM их содержат — открытая из веба
  страница справки теряет часть функциональности.
- **Счётчик неудачных входов живёт в памяти процесса.** При втором инстансе API
  лимит начнёт считаться на каждом отдельно.
