# parser — парсеры новостей

Пакет `paddling-parser` получает список активных источников через Go API,
извлекает новости с сайтов с помощью HTTPX и BeautifulSoup4 и отправляет
материалы в `POST /api/news`. Для локального запуска выполните из корня
репозитория

```sh
docker compose up --build -d
uv run --package paddling-parser python -m parser.main
```

По умолчанию парсер обращается к `http://localhost:8081`. При другом
адресе задайте `BACKEND_BASE_URL`. Значение `BACKEND_API_KEY` должно
совпадать с `API_KEY` сервера. Настройки читаются из окружения и
корневого `.env`.

| Файл / папка | Назначение |
|---|---|
| [parser/config.py](parser/config.py) | Адрес сервера, ключ API, таймаут HTTP-запросов и User-Agent. |
| [parser/models.py](parser/models.py) | `NewsCategory` задаёт значения категории для JSON. `RawNewsItem` содержит данные, извлечённые со страницы источника. |
| [parser/infrastructure/http_client.py](parser/infrastructure/http_client.py) | `build_http_client()` — фабрика `httpx.AsyncClient` с таймаутом/User-Agent из настроек, для похода на сайты-источники. |
| [parser/infrastructure/backend_client.py](parser/infrastructure/backend_client.py) | `list_active_sources()` читает публичный `GET /api/sources`. `ingest_news(item, source_id)` отправляет `POST /api/news` с ключом `X-Api-Key`. При повторном импорте того же URL API возвращает существующую новость. |
| [parser/sources/rusraftfed.py](parser/sources/rusraftfed.py) | `RusRaftFedNewsSource` — первый реальный источник: [rusraftfed.ru/category/novosti-raftinga/](http://rusraftfed.ru/category/novosti-raftinga/) (Федерация рафтинга России). Логика парсинга вынесена в чистую функцию `_parse_html(html) -> list[RawNewsItem]`, отдельно от сетевого похода — тестируется на сохранённой фикстуре, без реальной сети. Категория угадывается по ключевым словам в заголовке/тексте (`_guess_category`). Без общей абстрактной базы — источник один, интерфейс ради одной реализации заводить не стали. |
| [parser/main.py](parser/main.py) | Точка входа: `list_active_sources()` → по `slug` находит нужный класс в `_SOURCES_BY_SLUG` → `fetch_latest()` → `ingest_news()` на каждый найденный материал. Источник без зарегистрированной реализации — пропускается с предупреждением, не падает. Ошибка на одной новости (например, бэкенд ответит 400 на невалидный `url`) не мешает отправить остальные; ошибка на одном источнике не мешает обработать остальные источники. Вызывается по расписанию (cron / systemd-timer на VPS, см. [../deploy/](../deploy/README.md)). |
| `tests/unit/sources/test_rusraftfed.py` | Тесты `_parse_html` на фикстуре `tests/fixtures/rusraftfed_news.html` (обрезанный реальный фрагмент разметки) — без сети. |

## Проверка парсера в августе 2026 года

При проверке парсера с работающим API и PostgreSQL 7 августа получились следующие результаты.

```
GET  /api/sources                 → 2 источника (rusraftfed, skitalets)
[парсер реально ходит на rusraftfed.ru, находит 6 материалов]
POST /api/news × 6                → 201 Created на каждый
[повторный прогон парсера]
POST /api/news × 6                → те же 6, дедуп по url на бэкенде — в
                                     news как было 6 строк, так и осталось
```

При повторной проверке с включённой авторизацией парсер передал ключ в заголовке `X-Api-Key` и получил тот же результат.

## Начальные источники

| slug | Сайт | Есть парсер? |
|---|---|---|
| `rusraftfed` | Федерация рафтинга России | ✅ `RusRaftFedNewsSource` |
| `skitalets-vodnyy-turizm` | skitalets.ru | ❌ пока нет — сайт блокирует автоматические запросы (анти-бот), см. ниже |

Liquibase создаёт обе записи при применении миграций. Источники можно добавлять, редактировать и отключать в панели `/admin`. [Миграция с начальными источниками](../backend/db/changelog/002-seed-sources.sql)

## Как искали источник (на будущее, если понадобится ещё один)

Отсеялись: **skitalets.ru** (анти-бот, TLS-хендшейк виснет после пары запросов),
**turclubmai.ru** (открывается, но последняя запись — ноябрь 2021, мёртв как
источник новостей), **risk.ru** (просроченный SSL-сертификат), **kanoe.ru**
(не открылся). Сработал **rusraftfed.ru** — активен, свежие записи каждую
неделю, простая статическая разметка, не блокирует.

Общее описание архитектуры — в [../docs/architecture.md](../docs/architecture.md).
