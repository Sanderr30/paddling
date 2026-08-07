# parser — парсеры новостей

Пакет `paddling-parser` (BeautifulSoup4 + HTTPX).

> ⚠️ **Сейчас нерабочий.** Раньше переиспользовал `domain`/`application` из
> `app/` напрямую (общее Python-ядро, workspace-зависимость
> `paddling-app`) — с переходом `app/` на Java (2026-08-07) это перестало
> существовать: `paddling-app` убрана из зависимостей, но код в
> `main.py`/`sources/rusraftfed.py` всё ещё импортирует несуществующий
> `app.domain`/`app.application`. Чинить будем после того, как у
> Java-бэкенда появится HTTP API — `parser` станет сохранять новости
> через `POST`, а не вызовом use case'а в процессе. Сама логика парсинга
> (`_parse_html`) реально рабочая и протестированная (см. таблицу ниже) —
> сломан только слой интеграции с `app/`.

| Файл / папка | Назначение |
|---|---|
| [parser/config.py](parser/config.py) | `ParserSettings` (pydantic-settings): `database_url`, `parser_request_timeout`, `parser_user_agent`. `.env` ищется по абсолютному пути от `__file__` — та же причина, что и в `app/config/settings.py`. |
| [parser/infrastructure/http_client.py](parser/infrastructure/http_client.py) | `build_http_client()` — фабрика `httpx.AsyncClient` с таймаутом/User-Agent из настроек. Используется всеми `sources/`. |
| [parser/sources/rusraftfed.py](parser/sources/rusraftfed.py) | `RusRaftFedNewsSource(INewsSource)` — первый реальный источник: [rusraftfed.ru/category/novosti-raftinga/](http://rusraftfed.ru/category/novosti-raftinga/) (Федерация рафтинга России). Логика парсинга вынесена в чистую функцию `_parse_html(html) -> list[RawNewsItem]`, отдельно от сетевого похода — тестируется на сохранённой фикстуре, без реальной сети. Категория угадывается по ключевым словам в заголовке/тексте (`_guess_category`). |
| [parser/main.py](parser/main.py) | Точка входа: берёт активные источники через `ISourceRepository.list_active()`, по `slug` находит нужный класс в `_SOURCES_BY_SLUG`, зовёт `fetch_latest()` → `SaveParsedNewsUseCase`. Источник без зарегистрированной реализации — пропускается с предупреждением, не падает. Ошибка одного источника не мешает обработать остальные (try/except + commit на каждый источник отдельно). Вызывается по расписанию (cron / systemd-timer на VPS, см. [../deploy/](../deploy/README.md)). |
| `tests/unit/sources/test_rusraftfed.py` | Тесты `_parse_html` на фикстуре `tests/fixtures/rusraftfed_news.html` (обрезанный реальный фрагмент разметки) — без сети. |

## Активные источники (`sources` в БД)

| slug | Сайт | Есть парсер? |
|---|---|---|
| `rusraftfed` | Федерация рафтинга России | ✅ `RusRaftFedNewsSource` |
| `skitalets-vodnyy-turizm` | skitalets.ru | ❌ пока нет — сайт блокирует автоматические запросы (анти-бот), см. память проекта |

Заводятся seed-миграциями в `app/`, не через API (см. `docs`/`app/README.md`).

## Как искали источник (на будущее, если понадобится ещё один)

Отсеялись: **skitalets.ru** (анти-бот, TLS-хендшейк виснет после пары запросов),
**turclubmai.ru** (открывается, но последняя запись — ноябрь 2021, мёртв как
источник новостей), **risk.ru** (просроченный SSL-сертификат), **kanoe.ru**
(не открылся). Сработал **rusraftfed.ru** — активен, свежие записи каждую
неделю, простая статическая разметка, не блокирует.

Общее описание архитектуры — в [../docs/architecture.md](../docs/architecture.md).
