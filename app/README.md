# app — бэкенд (луковая архитектура)

Пакет `paddling-app` (импортируется как `app`). Это ядро всего проекта:
и `bot/`, и `parser/` подключают его как workspace-зависимость и
переиспользуют слои `domain`/`application`, не дублируя их у себя.

Дальнейшая разработка идёт **изнутри наружу**: `domain/` → `application/` →
`infrastructure/` → `presentation/`. Общее описание правил зависимостей —
в [../docs/architecture.md](../docs/architecture.md).

## Файлы верхнего уровня

| Файл | Назначение |
|---|---|
| [pyproject.toml](pyproject.toml) | Зависимости backend'а: fastapi, sqlalchemy, alembic, asyncpg, pydantic-settings, jinja2 и т.д. Dev-зависимости (pytest, httpx) — в `[dependency-groups]`. |
| [alembic.ini](alembic.ini) | Конфиг Alembic. `script_location` указывает на `app/infrastructure/database/migrations`. |
| [app/main.py](app/main.py) | Точка входа FastAPI — пока заглушка. Здесь появится создание `FastAPI()`, подключение роутеров, middlewares, DI-контейнера. |

## `app/domain/` — ядро, чистая бизнес-модель

Ничего не знает про FastAPI, SQLAlchemy, HTTP и даже про понятие
"репозиторий" — только сущности и бизнес-правила. Реализовано на голых
`dataclasses` из стандартной библиотеки — ноль внешних зависимостей.

- **`entities/`** — сущности с идентичностью (равенство только по `id`,
  см. `entities/base.py: Entity`):
  - `News` — новость: `title`, `url`, `source_id`, `category`,
    `published_at`, `summary`, `image_url`, `is_published`. Поведение:
    `publish()` / `unpublish()`.
  - `Source` — источник, который обходит парсер: `name`, `slug`,
    `base_url`, `is_active`. Поведение: `activate()` / `deactivate()`.
- **`value_objects/`** — объекты-значения без идентичности, сравниваются по
  значению и неизменяемы (`frozen=True`):
  - `Url` — валидный абсолютный URL (http/https).
  - `Slug` — URL-безопасный идентификатор (`rafting-ru`).
  - `NewsCategory` — **фиксированный enum** категорий новости
    (`COMPETITIONS`, `GEAR`, `WATER_LEVELS`, `ROUTES`, `GENERAL`). Сознательно
    не отдельная сущность/таблица — категорий мало и админки для их
    управления пока нет: обсуждали и договорились начать с enum'а, менять
    набор — правкой кода и деплоем, а не через БД.
- **`exceptions/`** — доменные исключения, не HTTP-исключения:
  `DomainError` (база), `InvalidUrlError`, `InvalidSlugError`,
  `EmptyValueError` (пустое обязательное строковое поле).

## `app/application/` — сценарии использования

Знает только про `domain`. Это то, что будут вызывать и FastAPI-роутеры, и
Telegram-бот, и парсер.

- **`use_cases/`** — сами use case'ы («получить последние новости»,
  «сохранить спарсенную новость», «подписать пользователя на рассылку»).
- **`dto/`** — Data Transfer Objects для передачи данных между слоями,
  чтобы наружу не "утекали" доменные сущности напрямую.
- **`interfaces/`** — **все порты** (абстрактные контракты) для внешнего
  мира: `INewsRepository`, `INewsSource` (для парсеров), `INotifier` (для
  бота) и т.д. Use case'ы зависят только от этих интерфейсов, не от
  конкретной реализации.
- **`services/`** — прикладные сервисы, если логика не тянет на отдельный
  use case, но и не является доменной (например, оркестрация нескольких
  use case'ов).

## `app/infrastructure/` — реализация портов из `application/interfaces/`

- **`database/schema.dbml`** — схема БД в [DBML](https://dbml.dbdiagram.io/)
  (вставить на [dbdiagram.io](https://dbdiagram.io) для визуализации).
  Источник истины по бизнес-правилам — `domain/`, тут только персистентность.
  Таблицы `sources`, `news`; `category` — Postgres enum, не отдельная таблица
  (см. `domain.value_objects.NewsCategory`). Проверена на 3NF — разбор прямо
  в `Note` внутри файла.
- **`database/models/`** — SQLAlchemy ORM-модели (таблицы), должны
  соответствовать `schema.dbml`.
- **`database/repositories/`** — конкретные реализации портов, например
  `SqlAlchemyNewsRepository(INewsRepository)`.
- **`database/migrations/`** — Alembic: `env.py` (заглушка, ждёт
  `target_metadata` из моделей), `script.py.mako` (шаблон для генерации
  новых миграций), `versions/` (пустая, сюда лягут файлы миграций).
- **`external_services/`** — интеграции с внешними API, не относящиеся к
  парсингу сайтов (это отдельный пакет `parser/`) — например, внешний
  геокодер или погодный сервис для рек, если понадобится.

## `app/presentation/` — самый внешний слой

- **`api/v1/routers/`** — FastAPI-роутеры для JSON API.
- **`api/v1/schemas/`** — Pydantic-схемы запросов/ответов API.
- **`api/v1/dependencies/`** — FastAPI `Depends(...)` для API (сессия БД,
  текущий пользователь и т.п.).
- **`web/routers/`** — роутеры серверного рендеринга страниц (HTML, не
  JSON).
- **`web/templates/`** — Jinja2-шаблоны.
- **`web/static/{css,js,img}/`** — статика фронтенда (Tailwind CSS,
  Alpine.js, изображения).
- **`middlewares/`** — общие middleware (CORS, логирование запросов и
  т.п.).

## Сквозные технические папки

Формально вне луковых колец — это не бизнес-логика, а обвязка запуска
приложения.

- **`config/`** — настройки приложения (будущий `Settings` на
  pydantic-settings, читающий `.env`).
- **`di/`** — сборка зависимостей: какой реализацией подставлять
  каждый интерфейс (например, для `INewsRepository` — `SqlAlchemyNewsRepository`).

## `tests/`

- **`unit/`** — юнит-тесты `domain`/`application` без реальной БД.
  `unit/domain/test_entities.py` и `unit/domain/test_value_objects.py` уже
  покрывают `News`, `Source`, `Url`, `Slug`, `NewsCategory`.
- **`integration/`** — тесты с реальной/тестовой БД.
- **`e2e/`** — end-to-end через HTTP-клиент FastAPI.
