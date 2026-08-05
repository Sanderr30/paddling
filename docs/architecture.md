# Архитектура Paddling

## Общий подход

Монорепозиторий из трёх Python-пакетов (`uv workspace`) с общим доменным
ядром внутри `app/`:

- **`app/`** — backend на FastAPI, спроектирован по принципам **луковой архитектуры**.
- **`bot/`** — Telegram-бот (Aiogram 3.x), переиспользует `domain` и
  `application` слои из `app/` как зависимость workspace.
- **`parser/`** — парсеры новостей (BeautifulSoup4 + HTTPX), тоже
  переиспользуют `domain`/`application` из `app/`.

Общее ядро физически лежит в `app/`, а не в отдельном пакете — так и `bot`,
и `parser` подключают его напрямую (`paddling-app` как workspace-зависимость
в их `pyproject.toml`), не дублируя сущности и use cases.

## Слои луковой архитектуры (`app/app/`)

Правило зависимостей: **всё смотрит внутрь**. Domain ничего не знает о
внешних слоях; внешние слои знают о внутренних, но не наоборот.

```
presentation  →  application  →  domain
infrastructure  →  application, domain
```

- **`domain/`** — ядро. Только чистая модель: сущности (`entities/`), value
  objects (`value_objects/`), доменные исключения (`exceptions/`). Ноль
  зависимостей от FastAPI, SQLAlchemy, HTTP и даже от понятия "репозиторий" —
  это чистые бизнес-правила.
- **`application/`** — сценарии использования (`use_cases/`), DTO для
  передачи данных между слоями (`dto/`), все порты для внешнего мира
  (`interfaces/` — `INewsRepository`, `INewsSource`, `INotifier` и т.п.),
  прикладные сервисы (`services/`). Знает только про `domain`.
- **`infrastructure/`** — реализация портов: SQLAlchemy-модели и
  репозитории (`database/`), интеграции с внешними сервисами
  (`external_services/`). Реализует интерфейсы из `application/interfaces/`.
- **`presentation/`** — самый внешний слой:

  - `api/v1/` — JSON API (роутеры, Pydantic-схемы, зависимости FastAPI);
  - `web/` — серверный рендеринг страниц (Jinja2-шаблоны + статика
    Tailwind/Alpine.js через `StaticFiles`);
  - `middlewares/` — общие middleware FastAPI.
- **`config/`** и **`di/`** — сквозные технические заботы (настройки,
  логирование, сборка зависимостей), формально вне луковых колец.

## bot/ и parser/

Оба пакета — тонкие адаптеры вокруг `application`-сценариев из `app/`:

- `bot/` вызывает use cases (например, «показать последние новости»,
  «подписать пользователя на рассылку») и реализует Aiogram-специфичные
  вещи (`handlers/`, `keyboards/`, `middlewares/`).
- `parser/` реализует конкретные источники (`sources/`) — по одному
  модулю на сайт/источник, каждый реализует порт `INewsSource` из
  `app.application.interfaces`, и вызывает use case «сохранить новость».

## Инфраструктура (`deploy/`)

- `nginx/` — конфиг реверс-прокси для VPS.
- `systemd/` — юниты для `app`, `bot`, `parser`.
- `scripts/` — `backup_db.sh` (pg_dump по cron) и `restore_db.sh`.
