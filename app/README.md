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
  `EmptyValueError` (пустое обязательное строковое поле), `NewsNotFoundError`.

## `app/application/` — сценарии использования

Знает только про `domain`. Это то, что будут вызывать и FastAPI-роутеры, и
Telegram-бот, и парсер.

- **`use_cases/`** — готовы: `SaveParsedNewsUseCase` (дедуп по `url`, для
  парсера — **MVP: публикует сразу**, `news.publish()` перед сохранением,
  без модерации), `ListPublishedNewsUseCase` (фильтр по категории +
  пагинация), `PublishNewsUseCase`/`UnpublishNewsUseCase` (для ручного
  скрытия отдельных новостей позже, кидают `NewsNotFoundError`, если
  `news_id` не найден). Зависят только от `INewsRepository`, никогда от
  конкретной реализации — проверено тестами на фейковом in-memory
  репозитории (`tests/unit/application/fakes.py`), без реальной БД.
- **`dto/`** — Data Transfer Objects для передачи данных между слоями,
  чтобы наружу не "утекали" доменные сущности напрямую. Пока `RawNewsItem`.
- **`interfaces/`** — **все порты** (абстрактные контракты) для внешнего
  мира: `INewsRepository`, `ISourceRepository`, `INewsSource` (для
  парсеров), `INotifier` (для бота). Use case'ы зависят только от этих
  интерфейсов, не от конкретной реализации.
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
- **`database/models/`** — SQLAlchemy ORM-модели: `SourceModel`, `NewsModel`
  (SQLAlchemy 2.0, типизированный `Mapped`/`mapped_column`). Соответствуют
  `schema.dbml` (проверено — сгенерированный `CREATE TABLE` совпадает).
  Осознанно **отдельные классы** от `domain.entities.News`/`Source`, а не
  один класс на двоих (обсуждали на примере Java-проекта с
  `@Entity`-аннотацией прямо на domain-классе — решили держать строгое
  разделение). `NewsModel.category` переиспользует `domain.value_objects.
  NewsCategory` напрямую (infrastructure → domain — разрешённое направление
  зависимости). Никакого `relationship()` между `NewsModel`/`SourceModel` —
  только `source_id`, как и в domain-сущности `News`, — чтобы не тащить за
  собой ленивую/жадную подгрузку и не наступить на N+1.
- **`database/session.py`** — `engine` (async, из `Settings.database_url`),
  `async_session_factory`, `get_session()` — открывает сессию и **сама
  коммитит** в конце (или роллбэкает при исключении). Это важно: без
  явного `commit()` тут SQLAlchemy при выходе из `async with` тихо
  откатывает всё несохранённое — поймали это как реальный баг при
  сквозной проверке (publish() через HTTP отвечал `is_published: true`, но
  в списке новость не появлялась, потому что коммита не было).
- **`database/repositories/`** — `SqlAlchemyNewsRepository(INewsRepository)`,
  `SqlAlchemySourceRepository(ISourceRepository)`. Переводят `NewsModel ↔
  News`/`SourceModel ↔ Source` вручную (`_to_model`/`_to_entity`). `add()` —
  чистый insert (`session.add`), `update()` — через `session.merge()`
  (нужен, чтобы сохранять эффект `News.publish()`/`Source.activate()` —
  изначально в интерфейсах был только `add`, добавили `update` по ходу
  реализации). **Реально прогнано на Postgres** (не только структурно) —
  сохранение, дедуп по `url`, публикация, `ON DELETE RESTRICT` — всё
  проверено вживую. ⚠️ Т.к. между `NewsModel`/`SourceModel` нет
  `relationship()` (осознанно, см. domain-раздел), SQLAlchemy не видит
  зависимость `news.source_id → sources.id` и не упорядочивает INSERT'ы
  сам — при сохранении новой `Source` и `News` в одной транзакции нужен
  явный `await session.flush()` между ними, иначе форин-ки может
  выполниться раньше вставки источника.
- **`database/migrations/`** — Alembic: `env.py` (async-совместимый,
  `target_metadata = Base.metadata` из моделей), `script.py.mako` (шаблон
  для генерации новых миграций), `versions/` — первая миграция
  (`b0682207d532_create_sources_and_news_tables.py`) уже есть: создаёт
  `sources`, enum `news_category`, `news`, все индексы. Стиль — **сырой SQL**
  внутри `op.execute()`, не autogenerate DSL (обсуждали на примере вашего
  Java/Liquibase-подхода). Alembic подтверждает как единственный `head`; на
  реальном Postgres ещё не прогонялась (нужен Docker).
- **`external_services/`** — интеграции с внешними API, не относящиеся к
  парсингу сайтов (это отдельный пакет `parser/`) — например, внешний
  геокодер или погодный сервис для рек, если понадобится.

## `app/presentation/` — самый внешний слой

- **`api/v1/routers/news.py`** — `GET /news` (список опубликованных,
  фильтр по категории + пагинация), `POST /news/{id}/publish`,
  `POST /news/{id}/unpublish`. Здесь `NewsNotFoundError` (доменное
  исключение) превращается в `HTTPException(404)` — это и есть та самая
  граница presentation-слоя. ⚠️ Без авторизации — модерационные эндпоинты
  сейчас открыты всем, добавить auth до продакшена.
- **`api/v1/schemas/news.py`** — `NewsRead` (Pydantic), метод
  `from_entity()` конвертирует доменный `News` в ответ API.
- **`api/v1/dependencies/`** — цепочка FastAPI `Depends`: `get_db_session`
  (алиас на `infrastructure/database/session.py:get_session`) →
  `get_news_repository` → `get_*_use_case`. Обычный `Depends()`, без
  отдельного DI-фреймворка.
- **`api/v1/router.py`** — собирает роутеры v1 в один `api_router` с
  префиксом `/api/v1`, подключается в `app/main.py`.
- **`web/routers/news.py`** — `GET /` — единственная страница сайта:
  список опубликованных новостей + фильтр по категории (`?category=...`),
  через `ListPublishedNewsUseCase` (переиспользует те же
  `api/v1/dependencies`, что и JSON API — не дублирует DI). Реально
  проверено в браузере (desktop + mobile), фильтры и пустое состояние
  работают.
- **`web/templates/`** — `base.html` (общий layout, Tailwind **через CDN**
  — без сборки, см. `<script src="https://cdn.tailwindcss.com">`, ноль
  Node.js в проекте), `news_list.html` (карточки новостей, картинка
  скрывается на мобильных).
- **`web/static/{css,js,img}/`** — пока пустые (`.gitkeep`), но
  примонтированы в `main.py` (`app.mount("/static", ...)`) на будущее —
  Tailwind через CDN пока не требует своих файлов.
- **`middlewares/`** — общие middleware (CORS, логирование запросов и
  т.п.).

## Сквозные технические папки

Формально вне луковых колец — это не бизнес-логика, а обвязка запуска
приложения.

- **`config/settings.py`** — `Settings` (pydantic-settings), `get_settings()`
  закэширован через `@lru_cache`. `.env` ищется по абсолютному пути
  (`Path(__file__).resolve().parents[3] / ".env"`), а не по текущей
  директории — иначе `uvicorn` (запускается из корня workspace) и `alembic`
  (запускается из `app/`) находили бы разные файлы.
- **`di/`** — пока пусто: сборка зависимостей сейчас живёт прямо в
  `presentation/api/v1/dependencies/` через обычный FastAPI `Depends()`
  (см. выше) — отдельный DI-контейнер не потребовался.

## `tests/`

- **`unit/`** — юнит-тесты `domain`/`application` без реальной БД (32 теста,
  все зелёные). `unit/domain/` — `News`, `Source`, `Url`, `Slug`,
  `NewsCategory`. `unit/application/` — use case'ы против
  `fakes.FakeNewsRepository` (in-memory реализация `INewsRepository` только
  для тестов — не через SQLAlchemy).
- **`integration/`** — тесты с реальной/тестовой БД (ещё не написаны, нужен
  Docker/Postgres).
- **`e2e/`** — end-to-end через HTTP-клиент FastAPI.
