# app — бэкенд (Java, луковая архитектура)

Gradle-проект (`ru.egorov.paddling`), не участвует в uv workspace. До
2026-08-07 бэкенд был на Python/FastAPI — полностью рабочая версия осталась
в истории git (см. корневой [README.md](../README.md#статус)).

Архитектурные решения сверены с car dealership pet-проектом пользователя
(тот же онион-стиль) — где отличаются, отличие обозначено явно в коде
комментарием. Общее описание слоёв — в [../docs/architecture.md](../docs/architecture.md).

## Быстрый старт

```bash
./gradlew test              # юнит-тесты, офлайн, без БД (30 шт.)
docker compose up -d        # из корня репозитория — поднять Postgres
./gradlew integrationTest   # реальный save/find через Spring Data JPA на живом Postgres
```

## `domain/` — ядро, но теперь **с JPA-аннотациями прямо на классах**

Обсуждали отдельно: **вариант А** — домен = JPA `@Entity`, как ваш
`Car`/`Order`, а не строгое разделение domain/ORM (как было в Python-версии).
`domain/` больше не свободен от фреймворка — сознательная плата за меньше
кода и согласованность с референсом.

- **`Entity.java`** — `@MappedSuperclass`, `implements Persistable<UUID>`
  (нужно для upsert через `save<Entity>()` — Spring Data сам решает
  insert/update по `isNew()`, без лишнего `SELECT`), `@Id UUID id`,
  `updatedAt` (`@UpdateTimestamp`, общее для `sources`/`news` — в отличие
  от "created"-поля, которое у `Source` и `News` называется и значит
  по-разному, поэтому не в базовом классе). ⚠️ Одно сознательное отличие
  от вашего `BaseEntity`: `equals`/`hashCode` переопределены по `id` (у вас
  — нет, голый `Object`) — защита от JPA-ловушки с detached-сущностями в
  `HashSet`/как ключ `Map`.
- **`entities/News.java`**, **`entities/Source.java`** — `@Entity @Table`,
  `@Getter @Setter` (Lombok), `protected` no-arg конструктор (для
  Hibernate) + публичный обычный конструктор. `News.sourceId` —
  типизированный `SourceId`, **не** `@ManyToOne Source` (в отличие от
  вашего `Order.client`) — сознательно, против N+1, конвертируется
  `SourceIdConverter`-ом (`@Converter(autoApply = true)`) в обычный
  UUID-столбец без загрузки объекта.
- **`model/Url.java`**, **`model/Slug.java`** — `@Embeddable record`, как
  ваш `Money`. `@AttributeOverride` на каждом использовании — оба поля
  `News` (`url`, `imageUrl`) одного embeddable-типа, иначе коллизия имени
  колонки.
- **`model/NewsCategory.java`** — `@Enumerated(EnumType.STRING)` +
  `@JdbcTypeCode(SqlTypes.NAMED_ENUM)`. ⚠️ **Реальная находка**: Postgres
  хранит `category` как нативный enum-тип (`news_category`), не `VARCHAR`.
  Обычного `@Enumerated(STRING)` недостаточно (кидает "column is of type
  news_category but expression is of type character varying") —
  `@JdbcTypeCode(SqlTypes.NAMED_ENUM)` чинит биндинг типа. Ловили ещё
  попытку прикрутить `@Convert` (чтобы слать `getValue()` вроде "routes"
  вместо `Enum.name()` вроде "ROUTES") — эта комбинация **роняла Spring
  context** (`NullPointerException` внутри Hibernate `EnumHelper`).
  Решили иначе: **значения самого enum'а в Postgres переведены в верхний
  регистр** (`ALTER TYPE news_category RENAME VALUE 'routes' TO 'ROUTES'`
  и т.д., применено к реальной БД — Postgres сам обновил существующие
  строки), чтобы совпадать с `Enum.name()` без всякого конвертера.
- **`exceptions/shared/`** — `EntityNotFoundException`, `DomainValidationException`.

## `application/`

- **`abstractions/`** — `NewsRepository`, `SourceRepository`, `NewsSource`
  (для парсера), `Notifier` (для бота). `save<Entity>()` — один
  метод-upsert.
- **`dto/RawNewsItem.java`** — сырые данные от парсера, `record`.
- **`services/NewsService.java`** — один сервис, несколько методов
  (`saveParsedNews`, `listPublishedNews`, `publishNews`, `unpublishNews`).
  `@Service`, синхронный (без async/await).

## `infrastructure/persistence/` — Spring Data JPA слой

- **`repositories/{NewsJpaRepository,SourceJpaRepository}.java`** —
  `extends JpaRepository<Entity, UUID>`, как ваши `CarJpaRepository` и
  т.п. Кастомные finder'ы через derived query methods
  (`findByPublishedTrueAndCategoryOrderByPublishedAtDesc` и т.п.).
- **`adapters/{NewsRepositoryAdapter,SourceRepositoryAdapter}.java`** —
  `@Component`, реализуют порты из `application/abstractions`, оборачивая
  JPA-репозитории — как ваши `CarRepositoryAdapter`. `findPublished(category,
  limit, offset)` внутри переводит `limit/offset` в Spring Data `Pageable`
  (`PageRequest.of(offset / limit, limit)`) — предполагается, что offset
  кратен limit (постраничная выдача); произвольный offset так не
  поддержать без ручного `LIMIT/OFFSET` в `@Query`.

## Реально проверено на живом Postgres (не только `ddl-auto=validate`)

`src/integrationTest/java/.../PersistenceIntegrationTest.java` (`@SpringBootTest`,
`@Transactional` — сам откатывает данные после теста) реально сохраняет и
находит `Source`/`News` через настоящие Spring Data репозитории на БД,
поднятой ещё в Python/Alembic-эпоху (`docker compose up -d` из корня).
Подтверждено: контекст поднимается с `ddl-auto: validate` (JPA-маппинг
совпадает со схемой), `save`/`findByUrl`/`findPublished` работают,
embeddable `Url`/`Slug`, `SourceIdConverter`, нативный Postgres enum —
всё вживую, не в теории.

⚠️ **Testcontainers пока не подключён** — в `build.gradle` есть закомментированная
заготовка под `integrationTest` source set (уже настроен, как у вас), но
сам тест сейчас идёт на уже поднятый `docker-compose`, не на одноразовый
контейнер. Часть транзитивных jar'ов `testcontainers-bom` не была в
офлайн-кэше на момент написания — понадобится сеть, чтобы подключить.

## `presentation/` — Spring REST, реально поднято и проверено по HTTP

- **`controllers/NewsController.java`** — `@RestController
  @RequestMapping("/api/news") @RequiredArgsConstructor` (как ваш
  `CarCatalogController` — конструктор через Lombok, не вручную, в отличие
  от `application/services/`, где у вас и у нас конструкторы явные).
  `GET /api/news` (query-параметры `category`/`limit`/`offset`),
  `POST /api/news/{newsId}/publish`, `POST /api/news/{newsId}/unpublish`.
  Без `/v1`-префикса — короче, чем в Python-версии, ближе к вашему
  `/api/catalog`.
- **`dto/response/news/NewsResponse.java`** — плоский `@Data`-DTO
  (`id`, `title`, `url`, `category`, `publishedAt`, `summary`, `imageUrl`,
  `published`), как ваш `CarResponse`.
- **`mappers/NewsWebMapper.java`** — **MapStruct** (`@Mapper(componentModel
  = "spring")`), как ваш `CarWebMapper`, не ручной маппинг. `category`
  явно замаплен на `category.value` (`NewsCategory.getValue()`, строчными
  — `"routes"`), а не на дефолтный `Enum.name()` (`"ROUTES"`) — иначе JSON
  API отдавал бы капсом.
- **`exceptionhandling/GlobalExceptionHandler.java`** — `@RestControllerAdvice`.
  ⚠️ **Сознательное отличие от референса**: у вас `ExceptionResponse` в
  `presentation/dto/response/shared/` объявлен, но нигде не подключён к
  `@ExceptionHandler` — доменные исключения улетали бы как сырой 500.
  Здесь реально связал: `EntityNotFoundException → 404`,
  `DomainValidationException → 400`, с телом `{message, time}` — та же
  граница presentation-слоя, что была в Python (`NewsNotFoundError →
  HTTPException(404)`).

### Реально поднято и проверено по HTTP (`./gradlew bootRun`)

```
GET  /api/news                    → [] или список, category в JSON строчными ("competitions")
GET  /api/news?category=GEAR      → фильтр работает
POST /api/news/{id}/publish       → 200, реально сохраняется в БД
POST /api/news/{id}/unpublish     → 200, новость пропадает из GET /api/news
POST /api/news/{случайный-id}/publish → 404 {"message": "...", "time": "..."}
```
Публикация/снятие с публикации проверены полным циклом на реальных
новостях с rusraftfed.ru (не тестовых данных) — publish → появляется в
списке, unpublish → пропадает, publish обратно → снова появляется.

## Чего ещё нет

- `parser/` (Python) по-прежнему нерабочий — ждёт HTTP API, который
  теперь есть (`POST /api/news`?) — пока нет эндпоинта именно для
  "сохранить спарсенную новость" (`SaveParsedNewsUseCase`/
  `saveParsedNews`), только publish/unpublish/list. Нужно добавить
  что-то вроде `POST /api/news/ingest` или отдельный internal-эндпоинт,
  прежде чем чинить `parser/`.
- Авторизации по-прежнему нет — `publish`/`unpublish` открыты всем.
- `bot/` (Python) не начат.

## Тесты

- **`src/test/`** — юнит-тесты, без БД, быстрые (30 тестов, `./gradlew test`).
  `FakeNewsRepository` — in-memory `NewsRepository` для тестов `NewsService`.
- **`src/integrationTest/`** — с реальным Postgres, отдельный source set
  (не входит в обычный `./gradlew test`), запускается через
  `./gradlew integrationTest`.
