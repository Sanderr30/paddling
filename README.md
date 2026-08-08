# Paddling

Умный агрегатор новостей про рафтинг и каякинг.

## Стек технологий

- **Бэкенд**: **Java 21 / Spring Boot (Gradle)**, луковая архитектура (см.
  ниже), схема БД — Liquibase, write-эндпоинты — за `X-Api-Key`. До
  2026-08-07 бэкенд был на Python/FastAPI — решили перейти на Java,
  история осталась в git (`git log app/`).
- **Telegram-бот**: Python (Aiogram 3.x) — пока не начат; будет ходить в
  бэкенд по HTTP API (общего Python-ядра с бэкендом больше нет, т.к.
  бэкенд не на Python).
- **Парсеры**: Python (BeautifulSoup4, HTTPX) — ходят в Java-бэкенд по
  HTTP (`GET /api/sources`, `POST /api/news`), Postgres напрямую не
  трогают. Полностью рабочий, проверен вживую на реальном источнике (см.
  [parser/README.md](parser/README.md)).
- **База данных**: PostgreSQL. Схему создаёт и ведёт сам Java-бэкенд
  (Liquibase, `app/src/main/resources/db/changelog/`) — на новом
  сервере/CI достаточно пустой БД, ничего вручную прогонять не нужно.
- **Фронтенд**: **React + Vite** (`web/`) + Tailwind CSS v4. Раньше
  рендерился сервером через Jinja2 в составе FastAPI, потом коротким
  статическим `index.html` (Tailwind+Alpine.js с CDN) в первой
  Java-версии — теперь нормальный React-проект со сборкой. Собирается в
  `app/src/main/resources/static/`, откуда Spring Boot отдаёт его сам
  (без Thymeleaf/отдельного контроллера) — один процесс, один деплой.
  Два экрана: `/` (публичный список) и `/admin` (модерация — publish/
  unpublish за `X-Api-Key`, введённым один раз и сохранённым в браузере).
- **Инфраструктура**: VPS (Ubuntu), автоматические бэкапы БД через
  `pg_dump` по cron, Nginx как реверс-прокси. Docker **не используется в
  production** — только локально, для разработки (см. ниже).
  ⚠️ `deploy/systemd/paddling-app.service` и `deploy/nginx/paddling.conf`
  всё ещё описывают Python/FastAPI-версию, не переписаны под Java.

Подробности архитектуры — в [docs/architecture.md](docs/architecture.md).

## Структура репозитория

```
paddling/
├── app/               # Бэкенд на Java/Gradle/Spring Boot — луковая архитектура, полностью рабочий
├── web/                # Веб-страница на React/Vite — собирается прямо в app/.../static/
├── bot/                # Telegram-бот (Aiogram, Python) — не начат
├── parser/             # Парсеры новостей (BS4 + HTTPX, Python) — полностью рабочий, ходит в app/ по HTTP
├── deploy/              # Nginx, systemd, скрипты бэкапа/восстановления БД (ещё Python-эпохи)
├── docs/                # Документация
├── docker-compose.yml  # ТОЛЬКО для локальной разработки (Postgres), в production не участвует
└── pyproject.toml       # Корень uv workspace — теперь только bot/ и parser/, app/ и web/ вне uv
```

`bot` и `parser` — члены единого [uv](https://docs.astral.sh/uv/) workspace
(общий lock-файл, независимые `pyproject.toml`). `app/` — отдельный
Gradle-проект, свой билд-инструмент, в uv workspace не участвует.

Подробный разбор файлов и папок каждого пакета — в его собственном README:

- [app/README.md](app/README.md) — Java-бэкенд, слои луковой архитектуры
- [web/README.md](web/README.md) — веб-страница (React/Vite)
- [bot/README.md](bot/README.md) — Telegram-бот
- [parser/README.md](parser/README.md) — парсеры новостей
- [deploy/README.md](deploy/README.md) — конфиги для VPS (nginx, systemd, бэкапы)

## Быстрый старт

```bash
# --- Бэкенд (Java) ---
cd app
./gradlew test        # юнит-тесты, офлайн, без БД
cd ..
docker compose up -d  # локальный Postgres
cd app
./gradlew bootRun     # схему создаёт Liquibase сам, на порту 8081
# http://localhost:8081/         — веб-страница (собрана заранее, см. web/README.md)
# http://localhost:8081/api/news — тот же REST API

# --- Фронтенд (React/Vite), для разработки с hot reload ---
cd ../web
npm install
npm run dev            # http://localhost:5173, /api проксируется на localhost:8081
# npm run build         # пересобрать в app/src/main/resources/static/ (нужно перед деплоем)

# --- Python-пакеты (bot/parser) ---
cd ..
uv sync

# Скопировать и заполнить переменные окружения
cp .env.example .env
# .env: BACKEND_API_KEY должен совпадать с API_KEY (или дефолтом
# app.security.api-key) на стороне app/ — см. app/README.md.

# Запустить парсер вручную (бэкенд должен быть поднят — см. выше)
uv run --package paddling-parser python -m parser.main

# Телеграм-бот пока не реализован
```

## Статус

- **Java-бэкенд** (`app/`): полностью рабочий. `domain/` + `application/`
  + `infrastructure/persistence/` (Spring Data JPA) + `presentation/`
  (Spring REST) + `infrastructure/security/` написаны и протестированы
  (60 юнит-тестов + 1 интеграционный на реальном Postgres). Схему БД
  ведёт сам, через Liquibase — не зависит от следов старой
  Python/Alembic-эпохи. Тело запроса валидируется Bean Validation
  (`@Valid`) прямо на границе HTTP — раньше `spring-boot-starter-validation`
  был подключён, но не использовался нигде; `POST /api/news` дополнительно
  проверяет, что `sourceId` ссылается на реально существующий источник
  (иначе 404, а не сырой 500 от FK-констрейнта). Публичный HTTP API:
  `GET /api/news`, `GET /api/sources` — без ограничений;
  `GET /api/news/all|/api/sources/all`, `POST /api/news|/api/sources`,
  `PUT /api/sources/{id}`, `POST /api/news/{id}/publish|/unpublish`,
  `POST /api/sources/{id}/activate|/deactivate` — требуют заголовок
  `X-Api-Key`. Полный CRUD для источников — не только сид-миграцией.
- **`web/`**: полностью рабочий React/Vite-фронтенд — публичный список
  новостей (`/`) + админ-панель (`/admin`, publish/unpublish за ключом).
  Собирается в `app/.../static/`, откуда Spring Boot отдаёт его как есть.
  Проверен вживую и в dev-режиме (прокси на живой API), и на
  прод-сборке, включая полный цикл модерации в браузере.
- **Python-бэкенд** (был в `app/` до 2026-08-07): полностью рабочая версия
  (use cases, БД, API, web-страница) осталась в истории git, см.
  `git log --oneline` и коммит "Полностью рабочий Python-бэкенд...".
- **`parser/`**: полностью рабочий. Ходит в Java-бэкенд по HTTP (с
  `X-Api-Key`), проверен вживую на реальном rusraftfed.ru — находит
  новости, шлёт их через `POST /api/news`, дедуп по `url` подтверждён
  сквозным прогоном.
- **`bot/`**: ещё не начат.
