# app — бэкенд (Java, луковая архитектура)

Gradle-проект (`ru.egorov.paddling`), не участвует в uv workspace (это
Python-инструмент для `bot/`/`parser/`, `app/` — отдельный мир).
До 2026-08-07 бэкенд был на Python/FastAPI — решили перейти на Java,
полностью рабочая Python-версия осталась в истории git (см. корневой
[README.md](../README.md#статус)).

Дальнейшая разработка идёт **изнутри наружу**, как и было на Python:
`domain/` → `application/` → `infrastructure/` → `presentation/`. Общее
описание правил зависимостей — в [../docs/architecture.md](../docs/architecture.md)
(написано под Python, но принципы те же — слои и направление зависимостей
не изменились).

## Быстрый старт

```bash
./gradlew test    # компилирует и прогоняет все тесты (30 шт., офлайн)
```

## `src/main/java/ru/egorov/paddling/domain/` — ядро, чистая бизнес-модель

Ничего не знает про Spring, JPA, HTTP. Портировано 1-в-1 с Python-версии.

- **`Entity.java`** — базовый класс сущностей, generic по типу id
  (`Entity<UUID>`), равенство/хэш только по `id` (`equals`/`hashCode`
  переопределены) — аналог питоновского `Entity` из `domain/entities/base.py`.
- **`entities/News.java`**, **`entities/Source.java`** — приватный
  конструктор + статические фабрики `create()` (новая сущность, генерирует
  `id`/`createdAt`) и `reconstruct()` (восстановление из БД, все поля
  явно). Поведение: `News.publish()`/`unpublish()`,
  `Source.activate()`/`deactivate()`.
- **`model/Url.java`**, **`model/Slug.java`** — value objects как Java
  `record` с валидацией в compact constructor — компактнее, чем
  питоновский `@dataclass(frozen=True)`.
- **`model/NewsCategory.java`** — enum, как и в Python: фиксированный
  набор (`COMPETITIONS`, `GEAR`, `WATER_LEVELS`, `ROUTES`, `GENERAL`),
  не отдельная таблица.
- **`exceptions/`** — `DomainException` (база, `RuntimeException`),
  `InvalidUrlException`, `InvalidSlugException`, `EmptyValueException`,
  `NewsNotFoundException`.

## `src/main/java/ru/egorov/paddling/application/`

Знает только про `domain`.

- **`abstractions/`** — порты как обычные Java `interface`:
  `NewsRepository`, `SourceRepository`, `NewsSource` (для парсера),
  `Notifier` (для бота).
- **`dto/RawNewsItem.java`** — сырые данные от парсера, Java `record`.
- **`usecases/`** — `SaveParsedNewsUseCase` (дедуп по url, авто-публикация
  для MVP — `news.publish()` перед сохранением), `ListPublishedNewsUseCase`,
  `PublishNewsUseCase`/`UnpublishNewsUseCase`. **Синхронные** — без
  async/await: пошли по блокирующей модели (как в Spring MVC), вся возня
  с asyncio/greenlet из Python-версии просто не нужна в Java.

## Чего ещё нет

- **`infrastructure/`** — JPA-сущности/репозитории под нашу
  `schema.dbml`-схему (сама схема осталась актуальной, БД не менялась).
  Нужно заново решить: домен = JPA `@Entity` в одном классе (как в вашем
  car dealership) или строгое разделение (как было в Python) — обсуждали
  этот же вопрос при работе над Python-версией, стоит пересмотреть теперь,
  когда мы реально в Java-экосистеме.
- **`presentation/`** — Spring REST-контроллеры (аналог `GET /news`,
  `POST /news/{id}/publish` из Python-версии).
- Собственно Spring Boot ещё не подключён (`build.gradle` — голый
  `java`-плагин + JUnit) — сейчас это просто библиотека с бизнес-логикой,
  не работающий сервис.

## Тесты

`src/test/java/...` зеркалит структуру `src/main/` — по тест-классу на
каждый класс домена/use case. `FakeNewsRepository` (в
`application/usecases/`) — in-memory реализация `NewsRepository` для
тестов use case'ов без БД, аналог `tests/unit/application/fakes.py` из
Python-версии.
