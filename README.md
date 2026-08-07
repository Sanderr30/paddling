# Paddling

Умный агрегатор новостей про рафтинг и каякинг.

## Стек технологий

- **Бэкенд**: Python 3.11+ (FastAPI, SQLAlchemy, Uvicorn)
- **Telegram-бот**: Python (Aiogram 3.x)
- **Парсеры**: Python (BeautifulSoup4, HTTPX)
- **База данных**: PostgreSQL
- **Фронтенд**: HTML5 + Tailwind CSS + Vanilla JS / Alpine.js (рендерится
  сервером через Jinja2, отдаётся тем же FastAPI-приложением)
- **Инфраструктура**: VPS (Ubuntu), автоматические бэкапы БД через
  `pg_dump` по cron, Nginx как реверс-прокси. Docker **не используется в
  production** — только локально, для разработки (см. ниже).

Подробности архитектуры — в [docs/architecture.md](docs/architecture.md).

## Структура репозитория

```
paddling/
├── app/            # FastAPI backend — луковая архитектура (domain/application/infrastructure/presentation)
├── bot/             # Telegram-бот (Aiogram), переиспользует domain/application из app/
├── parser/          # Парсеры новостей (BS4 + HTTPX), переиспользуют domain/application из app/
├── deploy/           # Nginx, systemd, скрипты бэкапа/восстановления БД
├── docs/             # Документация
├── docker-compose.yml # ТОЛЬКО для локальной разработки (Postgres), в production не участвует
└── pyproject.toml    # Корень uv workspace
```

Пакеты `app`, `bot`, `parser` — члены единого [uv](https://docs.astral.sh/uv/)
workspace: общий lock-файл, но независимые `pyproject.toml` и зависимости.

Подробный разбор файлов и папок каждого пакета — в его собственном README:

- [app/README.md](app/README.md) — слои луковой архитектуры (domain, application, infrastructure, presentation)
- [bot/README.md](bot/README.md) — Telegram-бот
- [parser/README.md](parser/README.md) — парсеры новостей
- [deploy/README.md](deploy/README.md) — конфиги для VPS (nginx, systemd, бэкапы)

## Быстрый старт (после того как появится код)

```bash
# Установить зависимости всех пакетов workspace
uv sync

# Скопировать и заполнить переменные окружения
cp .env.example .env

# Поднять локальный Postgres (только для разработки — не production!)
docker compose up -d

# Прогнать миграции
cd app && uv run alembic upgrade head && cd ..

# Запустить backend
uv run --package paddling-app uvicorn app.main:app --reload

# Запустить телеграм-бота
uv run --package paddling-bot python -m bot.main

# Запустить парсер вручную
uv run --package paddling-parser python -m parser.main
```

## Статус

Сейчас в репозитории только структура папок и базовые конфиги — бизнес-логика
ещё не написана.
