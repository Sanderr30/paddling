# Paddling

Умный агрегатор новостей про рафтинг и каякинг.

## Go-бэкенд

Один Go-сервис обслуживает ленту, админку и импорт от Python-парсера. HTTP-контроллеры вызывают прикладные сценарии, а репозитории обращаются к PostgreSQL через методы, сгенерированные sqlc для pgx/v5. Для локального запуска выполни из корня репозитория

```bash
docker compose --profile go up --build -d
curl -fsS http://127.0.0.1:8081/api/news
```

[Лента](http://127.0.0.1:8081/) и [панель редактора](http://127.0.0.1:8081/admin) используют тот же адрес. Compose поднимает PostgreSQL, применяет существующий changelog Liquibase и запускает API. Параметры локальной сборки и запуска описаны в [backend/README.md](backend/README.md), переключение существующего VPS — в [deploy/README.md](deploy/README.md#go-сервис-на-существующем-vps).

## Предыдущая версия на Java

Ниже — описание прежнего Java-бэкенда и его развёртывания. Исходники и конфигурация этой версии сохранены для сопровождения и отката.

## Стек технологий

- **Бэкенд**: **Java 21 / Spring Boot (Gradle)**, луковая архитектура (см.
  ниже), схема БД — Liquibase, write-эндпоинты защищены Spring Security —
  `X-Api-Key` только для `parser/` (роль `ROLE_SERVICE`, только `POST
  /api/news`), JWT-логин для `/admin` (роль `ROLE_ADMIN`, всё остальное
  под ключом). До 2026-08-07 бэкенд был на Python/FastAPI — решили
  перейти на Java, история осталась в git (`git log app/`).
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
  Два экрана: `/` (публичный список) и `/admin` (логин по паролю → JWT в
  `localStorage` → publish/unpublish и редактирование новостей,
  управление источниками — создание/правка/активация-деактивация).
- **Инфраструктура**: настоящий VPS (Ubuntu 24.04, 2 vCPU/2 ГБ), полностью
  задеплоено и работает на **https://rafting-news.ru** — `app/` поднят
  через systemd (`java -jar`), Postgres, Nginx как реверс-прокси + HTTPS
  (Let's Encrypt через `certbot`, автопродление), `ufw` ограничивает
  внешний доступ до SSH/80/443. Docker **не используется в production**
  — только локально, для разработки (см. ниже). `deploy/` переписан под
  Java и **прогнан на реальном сервере** (см. [deploy/README.md](deploy/README.md)).
  ⚠️ Бэкапы БД по cron ещё не подключены на самом сервере (скрипт готов,
  `deploy/scripts/backup_db.sh`), `parser/` там же ещё не развёрнут —
  новостей на живом сайте пока нет, только 2 источника.

Подробности архитектуры — в [docs/architecture.md](docs/architecture.md).

## Структура репозитория

```
paddling/
├── app/               # Бэкенд на Java/Gradle/Spring Boot — луковая архитектура, полностью рабочий
├── web/                # Веб-страница на React/Vite — собирается прямо в app/.../static/
├── bot/                # Telegram-бот (Aiogram, Python) — не начат
├── parser/             # Парсеры новостей (BS4 + HTTPX, Python) — полностью рабочий, ходит в app/ по HTTP
├── deploy/              # Nginx, systemd, скрипты бэкапа/восстановления/деплоя — под Java, прогнано на реальном VPS
├── docs/                # Документация
├── docker-compose.yml  # ТОЛЬКО для локальной разработки (Postgres), в production не участвует
└── pyproject.toml       # Корень uv workspace — теперь только bot/ и parser/, app/ и web/ вне uv
```

`bot` и `parser` — члены единого [uv](https://docs.astral.sh/uv/) workspace
(общий lock-файл, независимые `pyproject.toml`). `app/` — отдельный
Gradle-проект, свой билд-инструмент, в uv workspace не участвует.

Подробный разбор файлов и папок каждого пакета — в его собственном README:

- [app/README.md](app/README.md) — Java-бэкенд, слои луковой архитектуры
  ([CHANGELOG.md](app/CHANGELOG.md) — хронология с датами и находками)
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
  (72 юнит-теста + 1 интеграционный на реальном Postgres). Схему БД
  ведёт сам, через Liquibase — не зависит от следов старой
  Python/Alembic-эпохи. Тело запроса валидируется Bean Validation
  (`@Valid`) прямо на границе HTTP; `POST /api/news` дополнительно
  проверяет, что `sourceId` ссылается на реально существующий источник
  (иначе 404, а не сырой 500 от FK-констрейнта). Два независимых
  механизма авторизации в одном security filter chain (см.
  `app/README.md`, "Логин и JWT"): `X-Api-Key` → `ROLE_SERVICE`, только
  `POST /api/news` (для `parser/`); JWT (`Authorization: Bearer`) →
  `ROLE_ADMIN`, всё остальное закрытое — `GET /api/news/all|
  /api/sources/all`, `POST /api/sources`, `PUT /api/news/{id}|
  /api/sources/{id}`, `POST /api/news/{id}/publish|/unpublish`,
  `POST /api/sources/{id}/activate|/deactivate`. `GET /api/news`,
  `GET /api/sources` — без ограничений. Полный CRUD для источников — не
  только сид-миграцией (`DELETE` намеренно нет — только деактивация).
- **`web/`**: полностью рабочий React/Vite-фронтенд — публичный список
  новостей (`/`) + админ-панель (`/admin`, логин/пароль → JWT). Две
  вкладки: "Новости" (publish/unpublish + редактирование заголовка/
  категории/описания/картинки прямо в карточке) и "Источники" (создание,
  редактирование, активация/деактивация). Собирается в `app/.../static/`,
  откуда Spring Boot отдаёт его как есть. Проверен вживую, не только
  curl'ом: dev-режим (прокси на живой API) и прод-сборка, полный цикл
  модерации + редактирования + управления источниками в браузере,
  включая обработку протухшего JWT (401 → авто-разлогин с сообщением).
- **Python-бэкенд** (был в `app/` до 2026-08-07): полностью рабочая версия
  (use cases, БД, API, web-страница) осталась в истории git, см.
  `git log --oneline` и коммит "Полностью рабочий Python-бэкенд...".
- **`parser/`**: полностью рабочий. Ходит в Java-бэкенд по HTTP (с
  `X-Api-Key`), проверен вживую на реальном rusraftfed.ru — находит
  новости, шлёт их через `POST /api/news`, дедуп по `url` подтверждён
  сквозным прогоном.
- **Деплой** (`deploy/`, без учёта `bot/`): **задеплоено на реальный
  VPS и полностью работает на https://rafting-news.ru** (Ubuntu 24.04,
  2 vCPU/2 ГБ). `paddling-app.service` реально стартует, Liquibase
  накатывает схему с нуля на чистой БД, Nginx проксирует правильно и
  терминирует HTTPS (Let's Encrypt через `certbot`, автопродление),
  `ufw` ограничивает доступ снаружи до SSH/80/443 — всё подтверждено
  вживую на настоящем Linux, не только синтаксически. Ещё не сделано:
  `parser/` на сервере не развёрнут (новостей на сайте пока нет, только
  2 источника), бэкапы БД по cron не подключены (скрипт готов) — см.
  `app/README.md`/`deploy/README.md` за подробностями.
- **`bot/`**: ещё не начат.
