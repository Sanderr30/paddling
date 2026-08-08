# parser — парсеры новостей

Пакет `paddling-parser` (BeautifulSoup4 + HTTPX). С 2026-08-07 полностью
рабочий: ходит в `app/` (Java/Spring Boot) по HTTP, никакого прямого
доступа к Postgres или общего Python-ядра с `app/` больше нет.

| Файл / папка | Назначение |
|---|---|
| [parser/config.py](parser/config.py) | `ParserSettings` (pydantic-settings): `backend_base_url` (адрес `app/`, по умолчанию `http://localhost:8081`), `backend_api_key` (общий секрет для `POST /api/news`, см. ниже), `parser_request_timeout`, `parser_user_agent`. `.env` ищется по абсолютному пути от `__file__` — та же причина, что и в старом `app/config/settings.py`. |
| [parser/models.py](parser/models.py) | `NewsCategory` (имена совпадают с Java `Enum.name()` — `COMPETITIONS`, `GEAR`, ...) и `RawNewsItem` — то, что парсер извлёк со страницы, ещё без `sourceId`. Раньше это были объекты из `app/` (Python), теперь — собственные DTO пакета, не зависящие ни от чего внешнего. |
| [parser/infrastructure/http_client.py](parser/infrastructure/http_client.py) | `build_http_client()` — фабрика `httpx.AsyncClient` с таймаутом/User-Agent из настроек, для похода на сайты-источники. |
| [parser/infrastructure/backend_client.py](parser/infrastructure/backend_client.py) | Клиент к Java-бэкенду: `list_active_sources()` (`GET /api/sources`) и `ingest_news(item, source_id)` (`POST /api/news`). Дедуп по `url` целиком на стороне бэкенда (`NewsService.saveParsedNews`) — повторный `ingest_news` для уже виденной новости не создаёт дубликат, просто возвращает существующую. Оба запроса шлют заголовок `X-Api-Key: {backend_api_key}` — на `GET /api/sources` (публичный) он просто игнорируется бэкендом, но так один клиент на оба случая, без раздвоения. |
| [parser/sources/rusraftfed.py](parser/sources/rusraftfed.py) | `RusRaftFedNewsSource` — первый реальный источник: [rusraftfed.ru/category/novosti-raftinga/](http://rusraftfed.ru/category/novosti-raftinga/) (Федерация рафтинга России). Логика парсинга вынесена в чистую функцию `_parse_html(html) -> list[RawNewsItem]`, отдельно от сетевого похода — тестируется на сохранённой фикстуре, без реальной сети. Категория угадывается по ключевым словам в заголовке/тексте (`_guess_category`). Без общей абстрактной базы — источник один, интерфейс ради одной реализации заводить не стали. |
| [parser/main.py](parser/main.py) | Точка входа: `list_active_sources()` → по `slug` находит нужный класс в `_SOURCES_BY_SLUG` → `fetch_latest()` → `ingest_news()` на каждый найденный материал. Источник без зарегистрированной реализации — пропускается с предупреждением, не падает. Ошибка на одной новости (например, бэкенд ответит 400 на невалидный `url`) не мешает отправить остальные; ошибка на одном источнике не мешает обработать остальные источники. Вызывается по расписанию (cron / systemd-timer на VPS, см. [../deploy/](../deploy/README.md)). |
| `tests/unit/sources/test_rusraftfed.py` | Тесты `_parse_html` на фикстуре `tests/fixtures/rusraftfed_news.html` (обрезанный реальный фрагмент разметки) — без сети. |

## Реально проверено вживую (2026-08-07)

Полный контур `parser → app/ (HTTP) → Postgres`, не только тесты на
фикстурах:

```
GET  /api/sources                 → 2 источника (rusraftfed, skitalets)
[парсер реально ходит на rusraftfed.ru, находит 6 материалов]
POST /api/news × 6                → 201 Created на каждый
[повторный прогон парсера]
POST /api/news × 6                → те же 6, дедуп по url на бэкенде — в
                                     news как было 6 строк, так и осталось
```

Повторено после добавления авторизации на бэкенде (`X-Api-Key`,
см. `app/README.md`) — тот же результат, парсер шлёт ключ сам,
никаких изменений в вызывающем коде не понадобилось.

## Активные источники (`sources` в БД)

| slug | Сайт | Есть парсер? |
|---|---|---|
| `rusraftfed` | Федерация рафтинга России | ✅ `RusRaftFedNewsSource` |
| `skitalets-vodnyy-turizm` | skitalets.ru | ❌ пока нет — сайт блокирует автоматические запросы (анти-бот), см. ниже |

Заводятся Liquibase-миграцией в `app/`
(`app/src/main/resources/db/changelog/002-seed-sources.sql`), не через API —
`GET /api/sources` только читает.

## Как искали источник (на будущее, если понадобится ещё один)

Отсеялись: **skitalets.ru** (анти-бот, TLS-хендшейк виснет после пары запросов),
**turclubmai.ru** (открывается, но последняя запись — ноябрь 2021, мёртв как
источник новостей), **risk.ru** (просроченный SSL-сертификат), **kanoe.ru**
(не открылся). Сработал **rusraftfed.ru** — активен, свежие записи каждую
неделю, простая статическая разметка, не блокирует.

Общее описание архитектуры — в [../docs/architecture.md](../docs/architecture.md).
