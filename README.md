# Paddling

Умный агрегатор новостей про рафтинг и каякинг.

## Стек технологий

- **Бэкенд**: **Java 21 (Gradle)** — планируется Spring Boot, луковая
  архитектура (см. ниже). До 2026-08-07 бэкенд был на Python/FastAPI —
  решили перейти на Java, история осталась в git (`git log app/`).
- **Telegram-бот**: Python (Aiogram 3.x) — пока ходит в бэкенд по HTTP
  API (общего Python-ядра с бэкендом больше нет, т.к. бэкенд не на Python).
- **Парсеры**: Python (BeautifulSoup4, HTTPX) — та же история, будут
  сохранять новости через HTTP API бэкенда. ⚠️ Сейчас `parser/`
  **нерабочий** — ждёт, пока у Java-бэкенда появится API (см.
  [parser/README.md](parser/README.md)).
- **База данных**: PostgreSQL
- **Фронтенд**: HTML5 + Tailwind CSS + Vanilla JS / Alpine.js. Раньше
  рендерился сервером через Jinja2 в составе FastAPI; с переходом на Java
  будет пересобран отдельно (Thymeleaf на бэкенде или отдаваться статикой).
- **Инфраструктура**: VPS (Ubuntu), автоматические бэкапы БД через
  `pg_dump` по cron, Nginx как реверс-прокси. Docker **не используется в
  production** — только локально, для разработки (см. ниже).

Подробности архитектуры — в [docs/architecture.md](docs/architecture.md).

## Структура репозитория

```
paddling/
├── app/            # Бэкенд на Java/Gradle — луковая архитектура (domain/application готовы, infrastructure/presentation в работе)
├── bot/             # Telegram-бот (Aiogram, Python) — будет ходить в app/ по HTTP
├── parser/          # Парсеры новостей (BS4 + HTTPX, Python) — будет ходить в app/ по HTTP; сейчас нерабочий
├── deploy/           # Nginx, systemd, скрипты бэкапа/восстановления БД
├── docs/             # Документация
├── docker-compose.yml # ТОЛЬКО для локальной разработки (Postgres), в production не участвует
└── pyproject.toml    # Корень uv workspace — теперь только bot/ и parser/, app/ вне uv (Gradle)
```

`bot` и `parser` — члены единого [uv](https://docs.astral.sh/uv/) workspace
(общий lock-файл, независимые `pyproject.toml`). `app/` — отдельный
Gradle-проект, свой билд-инструмент, в uv workspace не участвует.

Подробный разбор файлов и папок каждого пакета — в его собственном README:

- [app/README.md](app/README.md) — Java-бэкенд, слои луковой архитектуры
- [bot/README.md](bot/README.md) — Telegram-бот
- [parser/README.md](parser/README.md) — парсеры новостей
- [deploy/README.md](deploy/README.md) — конфиги для VPS (nginx, systemd, бэкапы)

## Быстрый старт

```bash
# --- Бэкенд (Java) ---
cd app
./gradlew test        # domain/application уже готовы и протестированы
# ./gradlew bootRun    # появится, когда добавим Spring Boot + infrastructure/presentation

# --- Python-пакеты (bot/parser) ---
cd ..
uv sync

# Скопировать и заполнить переменные окружения
cp .env.example .env

# Поднять локальный Postgres (только для разработки — не production!)
docker compose up -d

# Запустить телеграм-бота
uv run --package paddling-bot python -m bot.main

# Запустить парсер вручную (сейчас нерабочий, см. parser/README.md)
uv run --package paddling-parser python -m parser.main
```

## Статус

- **Java-бэкенд** (`app/`): `domain/` + `application/` написаны,
  скомпилированы и протестированы (30 тестов). `infrastructure/`
  (персистентность) и `presentation/` (REST API) ещё не написаны —
  сейчас это не работающий сервис, а только бизнес-логика.
- **Python-бэкенд** (был в `app/` до 2026-08-07): полностью рабочая версия
  (use cases, БД, API, web-страница) осталась в истории git, см.
  `git log --oneline` и коммит "Полностью рабочий Python-бэкенд...".
- **`parser/`**: логика парсинга rusraftfed.ru была реально протестирована
  на живом сайте и Postgres на Python-версии; сейчас нерабочий, ждёт
  HTTP API от Java-бэкенда.
- **`bot/`**: ещё не начат.
