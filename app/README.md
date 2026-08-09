# app — бэкенд (Java, луковая архитектура)

Gradle-проект (`ru.egorov.paddling`), не участвует в uv workspace. До
2026-08-07 бэкенд был на Python/FastAPI — полностью рабочая версия осталась
в истории git (см. корневой [README.md](../README.md#статус)).

Архитектурные решения сверены с car dealership pet-проектом пользователя
(тот же онион-стиль) — где отличаются, отличие обозначено явно в коде
комментарием. Общее описание слоёв — в [../docs/architecture.md](../docs/architecture.md).

## Быстрый старт

```bash
./gradlew test              # юнит-тесты, офлайн, без БД (72 шт.)
docker compose up -d        # из корня репозитория — поднять Postgres
./gradlew bootRun           # схему создаёт Liquibase сам, при первом запуске на пустой БД
./gradlew integrationTest   # реальный save/find через Spring Data JPA на живом Postgres

# Ingest (только parser/) — X-Api-Key:
curl -X POST localhost:8081/api/news -H "X-Api-Key: change-me" -H "Content-Type: application/json" -d '{...}'

# Модерация/CRUD (только человек) — сначала логин, дефолт admin/change-me:
curl -X POST localhost:8081/api/auth/login -H "Content-Type: application/json" -d '{"username":"admin","password":"change-me"}'
# → {"token": "..."} — дальше Authorization: Bearer <token>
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

- **`abstractions/`** — `NewsRepository`, `SourceRepository`, `Notifier`
  (для бота, пока не реализован — `bot/` не начат). `save<Entity>()` —
  один метод-upsert. ⚠️ **`NewsSource` (был здесь) удалён 2026-08-07** —
  это была pull-абстракция (`fetchLatest()`), спроектированная под
  Python-эпоху, когда парсер жил в том же процессе, что и бэкенд.
  Реальная архитектура вышла push: `parser/` (Python) сам ходит сюда по
  HTTP (`POST /api/news`), а не Java тянет данные из `parser/`. Держать
  неиспользуемый интерфейс, описывающий не ту модель, было бы вводящим
  в заблуждение.
- **`dto/RawNewsItem.java`** — то, что прислал парсер, `record`.
- **`services/NewsService.java`** — один сервис, несколько методов
  (`saveParsedNews`, `listPublishedNews`, `listAllNews`, `publishNews`,
  `unpublishNews`). `@Service`, синхронный (без async/await). Зависит и
  от `SourceRepository` (не только `NewsRepository`) — `saveParsedNews`
  проверяет, что переданный `sourceId` ссылается на реально существующий
  `Source`, иначе `EntityNotFoundException`; без этого битый `sourceId`
  падал бы сырым 500 на FK-констрейнте `news.source_id`.
- **`services/SourceService.java`** — `listActiveSources`/`listAllSources`
  (симметрия с `NewsService`) + `createSource`/`updateSource`/
  `activateSource`/`deactivateSource` — полный CRUD (см. отдельный
  раздел ниже). `createSource` сам проверяет дубликат `slug`
  (`DomainValidationException`, не голый 500 от Postgres-констрейнта);
  `updateSource` сам проверяет непустое имя — `Source.setName()` (Lombok)
  этого не делает.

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

## `db/changelog/` — Liquibase-миграции (схему теперь ведёт Java)

⚠️ **Реальная находка (2026-08-07)**: до этого таблицы `sources`/`news`
существовали только потому, что их когда-то создал Python/Alembic — у
Java-приложения не было **своих** миграций. `ddl-auto: validate` требует,
чтобы схема уже существовала; на новом сервере/CI с пустой БД `bootRun`
просто упал бы. Закрыто: `spring-boot-starter-liquibase` +
`db/changelog/db.changelog-master.yaml`, `ddl-auto` переключён с
`validate` на `none` (Liquibase — единственный источник правды о схеме,
Hibernate её больше не проверяет и не создаёт).

- **`001-create-sources-and-news-tables.sql`** — тот же DDL, что раньше
  был в Alembic-миграции `b0682207d532` (таблицы, индексы, FK
  `news.source_id → sources.id ON DELETE RESTRICT`), **кроме одного
  сознательного отличия**: enum `news_category` создаётся сразу с
  верхним регистром значений (`COMPETITIONS`, ...). В Python-эпоху был
  строчный, потом переименован вручную из-за конфликта с Hibernate (см.
  раздел `domain/` выше) — переигрывать эту историю в новом источнике
  правды смысла нет.
- **`002-seed-sources.sql`** — оба источника (`rusraftfed`,
  `skitalets-vodnyy-turizm`) с теми же `id`, что были в старых
  Alembic-сидах — на существующей dev-БД это позволило сохранить
  `news.source_id` без переливки данных.
- Формат — "formatted SQL" (`--liquibase formatted sql` +
  `--changeset author:id`), не декларативный YAML/XML — ради точного
  контроля над DDL (нативный Postgres enum плохо ложится на абстрактные
  change types) и читаемости диффа для тех, кто знает SQL, но не
  Liquibase.

**Проверено дважды, по-настоящему, не только `bootRun` без ошибок:**
1. Одноразовый Postgres-контейнер с нуля (`docker run` на отдельном
   порту, никогда не видел ни одной миграции) — `bootRun` поднял схему
   с нуля, `GET /api/news` вернул `[]`, оба источника засеяны. Это и
   есть тот сценарий "новый сервер/CI", ради которого всё затевалось.
2. Реальная dev-БД: слепок `news` (`pg_dump --data-only`) → снесли
   volume → подняли Postgres с нуля → `bootRun` (Liquibase создал схему
   и сиды) → восстановили 6 строк новостей из слепка. `./gradlew test
   integrationTest` — всё зелёное на пересозданной вручную-через-Liquibase
   БД.

### `db/schema.dbml` — визуальная диаграмма схемы

⚠️ Был в Python-эпохе (`app/app/infrastructure/database/schema.dbml`),
потерялся при переходе на Java (коммит `68155f0`) и не восстанавливался
до 2026-08-09 — реальный пробел, не намеренное решение. Пересоздан под
текущую живую схему (`sources`/`news`/`admin_users`, `news_category`
заглавными значениями). **Не источник правды** — им остаётся Liquibase
changelog, `.dbml` только для чтения глазами (например, вставить в
[dbdiagram.io](https://dbdiagram.io)) и не обновляется автоматически —
менять руками при изменении схемы.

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
  **`POST /api/news`** (ingest — сюда пишет `parser/`, см. ниже),
  `POST /api/news/{newsId}/publish`, `POST /api/news/{newsId}/unpublish`.
  Без `/v1`-префикса — короче, чем в Python-версии, ближе к вашему
  `/api/catalog`.
- **`controllers/SourceController.java`** — `GET /api/sources` (только
  активные, публичный) для `parser/` + полноценный CRUD для управления
  (см. отдельный раздел ниже). Изначально источники заводились только
  Liquibase-миграцией — теперь миграция нужна только для сида двух
  стартовых, дальше можно через API.
- **`dto/request/news/NewsIngestRequest.java`** — тело `POST /api/news`
  (`title`, `url`, `category`, `publishedAt`, `summary`, `imageUrl`,
  `sourceId`). `category` — обычная строка вида `"GEAR"` (`Enum.name()`),
  как и в query-параметре `GET /api/news?category=`.
- **`dto/response/news/NewsResponse.java`**, **`dto/response/source/SourceResponse.java`**
  — плоские `@Data`-DTO, как ваш `CarResponse`.
- **`mappers/NewsWebMapper.java`**, **`mappers/SourceWebMapper.java`** —
  **MapStruct** (`@Mapper(componentModel = "spring")`), как ваш
  `CarWebMapper`, не ручной маппинг. `category` в `NewsResponse` явно
  замаплен на `category.value` (`NewsCategory.getValue()`, строчными —
  `"routes"`), а не на дефолтный `Enum.name()` (`"ROUTES"`) — иначе GET
  отдавал бы капсом. ⚠️ Для обратного направления (`NewsIngestRequest →
  RawNewsItem`, `String → Url`) MapStruct **не** подхватывает
  канонический конструктор record'а как неявную конвертацию сам по
  себе — понадобился явный `default Url mapUrl(String value)` в
  мэппере; тогда MapStruct находит и использует его автоматически, без
  qualifier'ов в `@Mapping`.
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
GET  /api/sources                 → 2 активных источника (rusraftfed, skitalets)
GET  /api/news                    → [] или список, category в JSON строчными ("competitions")
GET  /api/news?category=GEAR      → фильтр работает
GET  /api/news/all                → и опубликованные, и скрытые (для админки, требует X-Api-Key)
POST /api/news                    → 201, дедуп по url (повторный POST того же url — та же новость, не дубликат)
POST /api/news/{id}/publish       → 200, реально сохраняется в БД
POST /api/news/{id}/unpublish     → 200, новость пропадает из GET /api/news
POST /api/news/{случайный-id}/publish → 404 {"message": "...", "time": "..."}
```
Публикация/снятие с публикации проверены полным циклом на реальных
новостях с rusraftfed.ru (не тестовых данных) — publish → появляется в
списке, unpublish → пропадает, publish обратно → снова появляется.

## Админ-панель (`GET /api/news/all` + `web/`)

Реальная проблема с моделью MVP "без модерации": `GET /api/news` отдаёт
только опубликованное — снятую с публикации новость неоткуда найти и
вернуть обратно, если единственный способ посмотреть список — тот же
публичный эндпоинт. `NewsRepository.findAllNews` /
`NewsService.listAllNews` / `GET /api/news/all` — тот же список, но без
фильтра по `published`, специально для админки в `web/`
([../web/README.md](../web/README.md)).

- **`SecurityConfig`**: `GET /api/news/all` — единственный защищённый
  `GET` во всём API, правило объявлено **до** общего `GET /api/**
  permitAll` — Spring Security берёт первое совпадение по порядку, более
  специфичное правило должно идти раньше общего.
- **`SpaController`**: прямой переход на `/admin` (например, из
  закладки, не с самого сайта) без этого контроллера получил бы честный
  404 — `WelcomePageHandlerMapping` отдаёт `index.html` только на `/`.
  `RequestDispatcher.forward("/index.html")` перенаправляет обработку
  того же запроса на статический файл — без ViewResolver'а/Thymeleaf,
  которых в проекте нет. Сам путь `/admin` публичный (см.
  `SecurityConfig`) — это просто HTML-оболочка, проверка ключа происходит
  на клиенте через `GET /api/news/all`.

**Проверено вживую в браузере**: `/admin` → форма ключа → неверный ключ
даёт `401` и понятную ошибку в форме → верный ключ (`change-me`) →
список из 6 новостей с кнопками "Скрыть"/"Опубликовать" → скрыл одну →
она пропала с публичной `/` (осталось 5), осталась видна в админке с
пометкой "скрыто" и жёлтой рамкой → опубликовал обратно → снова 6 на
публичной странице. Кнопка "Выйти" корректно сбрасывает ключ и
возвращает к форме.

`POST /api/news` дополнительно проверен сквозным прогоном настоящего
`parser/` (Python, HTTP-клиент) против живого `bootRun` — см.
[../parser/README.md](../parser/README.md#реально-проверено-вживую-2026-08-07):
6 материалов с rusraftfed.ru, повторный прогон не создал дубликатов.

### `PUT /api/news/{id}` — редактирование (2026-08-08)

Раньше в админке можно было только скрыть/показать новость — если
парсер неверно угадал категорию или заголовок пришёл с опечаткой,
исправить было нечем. `NewsService.updateNews` — правит `title`/
`category`/`summary`/`imageUrl`, **не** `url`/`sourceId`/`publishedAt`
(см. `NewsUpdateRequest` — сознательно не полная замена: `url` участвует
в дедупе по нему же, менять его тут значило бы разрешить незаметно
"переселить" новость на другой адрес). `PUT`, не `PATCH` — заменяет
весь этот набор полей целиком, та же семантика, что у
`SourceController.update` (`PUT /api/sources/{id}`).

Валидация в двух местах, как и у `updateSource`/`saveParsedNews`: Bean
Validation на `NewsUpdateRequest` (`@NotBlank title`, `@NotNull category`)
+ те же проверки внутри `NewsService.updateNews` — `News.setTitle()`/
`setCategory()` голые Lombok-сеттеры, сам сервис не должен полагаться на
то, что вызывающий (сейчас — только контроллер, но не обязательно
навсегда) обязательно прогонит DTO через `@Valid`.

Эндпоинт — `ROLE_ADMIN` (никакого отдельного правила в `SecurityConfig`
не понадобилось: не `GET` и не `POST /api/news`, поэтому естественно
попадает под общий `anyRequest().hasAuthority("ROLE_ADMIN")`).

**Проверено вживую**: без токена → 401; с `X-Api-Key` вместо JWT → 403
(редактирование не работа `parser/`); с валидным JWT — реально меняет
`title`/`category`/`summary` у настоящей новости с rusraftfed.ru,
подтверждено повторным `GET /api/news/all`; пустой `title` → 400.
Тестовые правки возвращены обратно на оригинальный текст после проверки.
72 юнит-теста (+5 в `NewsServiceTest.UpdateNews`), всё зелёное.

## CRUD для источников

Раньше источник заводился только Liquibase-миграцией — неудобно даже для
двух источников, ещё менее удобно, когда их станет больше. Полный набор
теперь в `SourceController`:

```
GET    /api/sources           → активные, публичный (как раньше)
GET    /api/sources/all       → и активные, и деактивированные — X-Api-Key
POST   /api/sources           → создать — X-Api-Key
PUT    /api/sources/{id}      → обновить name/baseUrl (полная замена, не partial-patch) — X-Api-Key
POST   /api/sources/{id}/activate    → X-Api-Key
POST   /api/sources/{id}/deactivate  → X-Api-Key
```

Осознанно **нет `DELETE`**: `news.source_id` — `ON DELETE RESTRICT`,
реальное удаление почти всегда упёрлось бы в привязанные новости.
`deactivate` — практический аналог удаления (пропадает из `GET
/api/sources`, из парсинга и с публичного вида), но данные и история не
теряются.

`SourceService.createSource` проверяет дубликат `slug` **до** записи в
БД (`findBySlug` → `DomainValidationException` → 400 с понятным
сообщением) — без этой проверки Postgres всё равно не пустил бы дубликат
(`unique`-констрейнт на `slug`/`base_url`), но там это был бы голый 500
(`DataIntegrityViolationException`), а не осмысленная ошибка для того,
кто заводит источник через API.

`SourceService.updateSource` тоже проверяет непустое имя сам — в отличие
от `new Source(...)`, `Source.setName()` (голый Lombok-сеттер) эту
проверку не делает, апдейтом можно было бы молча стереть имя в пустую
строку.

**Проверено вживую**: создание без ключа → 401; с ключом → 201;
повторное создание с тем же `slug` → 400 с понятным сообщением;
`GET /api/sources` сразу видит новый активный источник; `PUT` меняет
name/baseUrl; `deactivate` убирает источник из `GET /api/sources`, но он
остаётся виден в `GET /api/sources/all` с `"active": false`; `activate`
возвращает обратно. 44 юнит-теста (+8 в `SourceServiceTest`), все
зелёные.

## Bean Validation на границе HTTP

⚠️ **Реальная находка**, всплывшая при сверке с car dealership:
`spring-boot-starter-validation` был подключён в `build.gradle` с самого
начала (см. `presentation/` ниже), но **не использовался нигде** — ни
одной `@NotBlank`/`@NotNull`/`@Valid` во всём проекте. У референса —
системно, на каждом `*CreateRequest`. Конкретное следствие для нас:
`NewsIngestRequest.publishedAt`/`sourceId` не были защищены вообще ни на
каком уровне (в отличие от `title`/`url`, которые ловит `News`- и
`Url`-конструктор) — `POST /api/news` без `publishedAt` падал не в
понятный 400, а в сырой 500 от `NOT NULL`-ограничения БД где-то в недрах
Hibernate.

- **`@NotBlank`/`@NotNull` на `NewsIngestRequest`, `SourceCreateRequest`,
  `SourceUpdateRequest`** (`jakarta.validation.constraints`, прямо на
  компонентах record'ов — Hibernate Validator 8+/9+ полностью поддерживает
  аннотации на record-полях). `summary`/`imageUrl` в `NewsIngestRequest`
  сознательно без аннотаций — оба опциональны по домену (`News`-конструктор
  сам подставляет `""` для `null summary`, `imageUrl` может быть `null`).
- **`slug`/`baseUrl` в `SourceCreateRequest`/`SourceUpdateRequest` и так
  были бы отловлены** — `Slug`/`Url`-конструкторы уже кидают
  `DomainValidationException` на пустое/битое значение, `name` — через
  проверку в `Source`-конструкторе (`updateSource` — через свою, `Source.
  setName()`, голый Lombok-сеттер, этого не делает). Аннотации здесь не
  затыкают реальную дыру, а дают тот же результат раньше, на границе HTTP,
  и тем же однообразным способом, что и везде — системная практика, а не
  точечная заплатка только там, где нашли баг.
- **`GlobalExceptionHandler.handleInvalidRequestBody`** —
  `@ExceptionHandler(MethodArgumentNotValidException.class)` (то, что
  реально кидает Spring при провале `@Valid`, не `DomainValidationException`
  — другой источник ошибки). Формат ответа тот же `{message, time}`, что и
  у остальных исключений — единая граница API, а не два разных формата на
  два разных источника отказа. Несколько невалидных полей — сообщения
  через `; ` в одну строку (`"publishedAt: ...; sourceId: ..."`).

**Тесты — без Spring-контекста**: `@WebMvcTest` недоступен офлайн в этой
версии Spring Boot (см. раздел `infrastructure/security/` ниже), но
Bean Validation можно проверить и без него — `Validation.
buildDefaultValidatorFactory().getValidator()` (чистый Jakarta Validation
API) валидирует record прямо в юнит-тесте, без Spring вообще.
`NewsIngestRequestValidationTest`, `SourceRequestValidationTest` — 14
новых тестов, проверяют саму разметку аннотаций.

**Проверено вживую (то, ради чего всё затевалось)**: `POST /api/news`
без `publishedAt`/`sourceId` — раньше 500, теперь `400
{"message": "publishedAt: Поле 'publishedAt' обязательно; sourceId: ..."}`;
пустой `title`/`name` — аналогично понятный 400; валидный запрос
по-прежнему проходит и сохраняется как раньше (201, реальная новость).
58 юнит-тестов, всё зелёное.

### `sourceId` — существование, не только `@NotNull`

Bean Validation выше проверяет только, что `sourceId` не `null` — не то,
что он ссылается на реально существующий `Source`. Без отдельной
проверки случайный/битый `sourceId` (например, баг в `parser/`) долетал
бы до FK-констрейнта `news.source_id → sources.id` и падал сырым 500, а
не понятным 404 — тот же класс проблемы, что и с `publishedAt` выше, но
это уже не Bean Validation (та не умеет ходить в БД), а бизнес-проверка
уровня `application/`.

`NewsService` теперь зависит и от `SourceRepository`, не только от
`NewsRepository` — `saveParsedNews` перед созданием `News` проверяет
`sourceRepository.findById(sourceId)`, кидает `EntityNotFoundException`
(→ 404), если пусто. Проверка **после** дедупа по `url`, не до: если
новость с таким `url` уже есть, метод просто возвращает её и до проверки
source вообще не доходит — тот же `sourceId`, который был на первый
вызов, второй раз можно не пересылать (и даже если пересланный отличается
или битый, на уже сохранённую новость это не влияет).

**Проверено вживую**: `POST /api/news` со случайным `sourceId`
(`00000000-0000-0000-0000-000000000000`) — раньше упал бы 500 на
FK-нарушении, теперь `404 {"message": "Источник ... не найден"}`;
с реальным `sourceId` — по-прежнему 201. 60 юнит-тестов (+2:
`throwsWhenSourceDoesNotExist`, `deduplicationByUrlWinsBeforeSourceCheck`
в `NewsServiceTest`), всё зелёное.

## `src/main/resources/static/` — собранный фронтенд, не исходники

Исходники веб-страницы теперь отдельный проект — [../web/](../web/README.md)
(React + Vite). `src/main/resources/static/` — это **build-артефакт**
(`npm run build` в `web/` кладёт готовые файлы прямо сюда, `vite.config.js`
→ `build.outDir`), не редактируется руками. Spring Boot отдаёт их как
есть (`WelcomePageHandlerMapping` — `index.html` автоматически становится
страницей `/`), без Thymeleaf, без единой строчки Java-кода под фронтенд.

⚠️ Если меняете `web/` — не забудьте `npm run build` и закоммитить
результат вместе с исходниками: `./gradlew bootRun` сам фронтенд не
пересобирает (Node не подключён к Gradle-сборке, сознательно — не
захотели тащить ещё один плагин ради небольшого проекта). Коммитим
собранное, а не `.gitignore`, чтобы `git clone && ./gradlew bootRun` без
`web/` работал сразу — тот же принцип, что и с Liquibase-миграциями
выше: минимум шагов на новом окружении.

## `infrastructure/security/` — авторизация write-эндпоинтов

Раньше `POST /api/news`, `publish`/`unpublish` были открыты всем — реальная
дыра, которую флагали с самого появления `presentation/`. Закрыто общим
секретом в заголовке (`X-Api-Key`) — на момент внедрения сознательно не
JWT/OAuth2: единственный, кто звал write-эндпоинты, был `parser/`
(машина) плюс ручные curl-вызовы для модерации. ⚠️ **С тех пор появился
второй потребитель — человек в `/admin`**, и для него `X-Api-Key` не
годится (2026-08-08, см. подраздел "Логин и JWT" ниже): ключ остался, но
сузился строго до `POST /api/news` (работа `parser/`), для человека —
полноценный логин.

- **`ApiKeyAuthFilter.java`** — `OncePerRequestFilter`, сверяет заголовок
  `X-Api-Key` с `app.security.api-key` (`application.yml`,
  `${API_KEY:change-me}` — реальный секрет на проде через переменную
  окружения). Сравнение через `MessageDigest.isEqual`, не `String.equals()`
  — защита от timing-атаки (обычное сравнение обрывается на первом
  несовпавшем символе, разница во времени ответа выдаёт длину совпавшего
  префикса секрета). Фильтр только проставляет аутентификацию при верном
  ключе — "пускать или нет" остаётся за `SecurityConfig`, как и полагается
  в Spring Security (кто ты / что тебе можно — разные ответственности).
- **`SecurityConfig.java`** — `GET /api/**` и статика (`/`, `/assets/**`,
  `/admin`) публичны. ⚠️ **С появлением ролей (2026-08-08) правила не
  просто `authenticated()`, а `hasAuthority(...)`** — `POST /api/news`
  требует именно `ROLE_SERVICE` (только `ApiKeyAuthFilter` его выдаёт),
  всё остальное защищённое — именно `ROLE_ADMIN` (только `JwtAuthFilter`).
  Без этого разделения общий `authenticated()` означал бы, что ключ от
  `parser/` параллельно годился бы и на `publish`/CRUD источников — а
  смысл логина именно в том, чтобы это было не так. `CSRF` выключен (не
  cookie/session-based API), `SessionCreationPolicy.STATELESS` (не заводим
  лишнюю `JSESSIONID`). ⚠️ **Реальная находка**: несуществующий
  статический файл (404) Spring Boot форвардит внутренним dispatch на
  `/error` — без явного `permitAll()` для `/error` такой forward сам
  попадал под общее правило и отдавал 401 вместо честного 404 (поймано
  вживую, не в теории — см. ниже).
- **`ApiKeyAuthEntryPoint.java`** — без ключа/с неверным ключом Spring
  Security сам вернул бы голый 401/403 без тела; здесь отдаётся тот же
  `{message, time}`, что и `GlobalExceptionHandler` для доменных исключений
  — единообразная граница API.
- **`PaddlingApplication.java`** — `@SpringBootApplication(exclude =
  UserDetailsServiceAutoConfiguration.class)`: без этого Spring Boot всё
  равно заводит дефолтного in-memory пользователя с рандомным паролем и
  шумит им в логе при каждом старте, хотя `httpBasic`/`formLogin`
  выключены и никто им не пользуется.

⚠️ **Реальная находка (Spring Boot 4 / Jackson 3)**: пакеты успели
переехать несколько раз за время разработки — `com.fasterxml.jackson.databind.ObjectMapper`
теперь `tools.jackson.databind.ObjectMapper` (Jackson 3.x, свежая мажорная
версия), `org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest`
теперь живёт в отдельном модуле `spring-boot-webmvc-test`, которого нет в
офлайн-кэше — поэтому `ApiKeyAuthFilterTest` тестирует сам фильтр
юнит-тестом (без Spring-контекста, как остальные тесты в `src/test/`), а
URL-правила `SecurityConfig` (что публично/что нет) проверены вживую
через `bootRun` + curl, задокументировано ниже, не через сеть ради теста.

**Проверено вживую (2026-08-07):** `GET /api/news`/`GET /api/sources` без
ключа — 200; `POST /api/news`/`publish` без ключа и с неверным ключом —
401 с телом `{message, time}`; с верным ключом — 201/200, реально
сохраняется; статика (`/`, `/assets/**`) не задета вообще. Полный цикл
`parser/` (реальный `python -m parser.main` с ключом в заголовке) против
живого `bootRun` — 6 материалов с rusraftfed.ru, все `POST /api/news` →
201, повторный прогон не создал дубликатов.

### Логин и JWT (2026-08-08)

Пользователь явно попросил "полноценный логин" вместо общего ключа для
`/admin`. Развилка (спросили явно, `AskUserQuestion`): полностью заменить
`X-Api-Key` логином и на `parser/` тоже, или гибрид — оставить ключ
только для `parser/`, добавить логин рядом. Выбрали **гибрид**: `parser/`
— машина, ей некому вводить пароль, `X-Api-Key` для неё — правильный
инструмент; для человека в браузере — логин.

- **`domain/entities/AdminUser.java`** — `username` + `passwordHash`
  (bcrypt, `PasswordEncoder` из Spring Security). Один аккаунт, без ролей
  (единственная роль и так "админ") и без регистрации/сброса пароля —
  не тот масштаб.
- **`AdminUserBootstrap.java`** — `ApplicationRunner`, не Liquibase-сид:
  если аккаунта с `app.security.admin-username` ещё нет — создаёт его из
  `ADMIN_USERNAME`/`ADMIN_PASSWORD` (`change-me` дефолт для dev, тот же
  принцип, что и `api-key`). Не трогает уже существующий аккаунт — иначе
  руками смененный пароль слетал бы на дефолтный при каждом рестарте.
- **`JwtService.java`** — самовыпущенный JWT (HS256, библиотека `jjwt`,
  не `spring-security-oauth2-jose`: та экосистема заточена под внешние
  JWK-эндпоинты внешнего identity-провайдера, у нас его нет и не будет —
  сами выпускаем, сами проверяем). `app.security.jwt-secret`, 12 часов
  жизни токена.
- **`AdminAuthService.java`** (`application/services/`) — логин:
  проверяет пароль (`passwordEncoder.matches`), выдаёт токен. ⚠️
  **Сознательное отступление от направления зависимостей**: единственное
  место в `application/`, напрямую использующее класс из
  `infrastructure/` (`JwtService`) — заводить порт ради одного
  вызывающего не показалось оправданным, тот же уровень прагматизма, что
  и решение "домен = JPA Entity" (см. `domain/` выше).
- **`JwtAuthFilter.java`** — параллельно `ApiKeyAuthFilter`, не вместо:
  проверяет `Authorization: Bearer <jwt>`, при валидном токене выдаёт
  `ROLE_ADMIN` (`ApiKeyAuthFilter` выдаёт `ROLE_SERVICE`) — так
  `SecurityConfig` различает "кто это" и раздаёт разные права.
- **`AuthController.java`** — `POST /api/auth/login`, единственный
  публичный `POST` во всём API (иначе первый токен получить неоткуда).
- **`AuthenticationFailedException`** (`domain/exceptions/shared/`) →
  401 через `GlobalExceptionHandler`, тот же `{message, time}`. Одно
  сообщение и на "нет такого username", и на "неверный пароль" — не
  подсказываем, что именно не так (иначе по ответу можно перебором
  вычислять существующие username'ы).

**Тесты — без Spring-контекста**, как и весь `infrastructure/security/`
до этого: `JwtServiceTest` (issue/validate по кругу, подделанная подпись
и токен от другого секрета отклоняются) и `AdminAuthServiceTest`
(`FakeAdminUserRepository`, реальный `BCryptPasswordEncoder`/`JwtService`
— неверный пароль/несуществующий username кидают
`AuthenticationFailedException`). 7 новых тестов.

**Проверено вживую**: `POST /api/auth/login` с неверным паролем — 401;
с верным (`admin`/`change-me` из дефолтного бутстрапа) — `{"token": "..."}`,
реальный JWT. Дальше — ровно то разделение ролей, ради которого всё
затевалось: JWT на `GET /api/news/all` — 200, но тот же JWT на
`POST /api/news` — 403 (`ROLE_ADMIN`, а нужен `ROLE_SERVICE`);
`X-Api-Key` на `GET /api/news/all` — тоже 403 (обратная сторона того же
разделения — ключ, дающий `ROLE_SERVICE`, туда, где нужен `ROLE_ADMIN`);
`X-Api-Key` на `POST /api/news` — по-прежнему 201, эта работа за ним и
осталась. JWT на `publish`/`unpublish` реальной новости — рабочий полный
цикл. 67 юнит-тестов + 1 интеграционный, всё зелёное.

## Чего ещё нет

- Ролей несколько уровней (например "модератор" отдельно от "супер-админа")
  нет — только один аккаунт с одной ролью `ROLE_ADMIN` (см. "Логин и JWT"
  выше). Осознанное упрощение под текущий масштаб ("один админ"), не
  забытое — колонки `role` в `admin_users` нет вообще, `JwtAuthFilter`
  жёстко присваивает `ROLE_ADMIN` любому валидному токену.
- `bot/` (Python) не начат.
- `deploy/` переписан под `java -jar`/Spring Boot (systemd-юнит, Nginx,
  `.env.example`, playbook "с нуля" — см. [../deploy/README.md](../deploy/README.md)),
  но **ни разу не прогнан на реальном Linux-сервере** — разработка шла
  на macOS, где нет ни `systemd`, ни `nginx`. Всё, что можно было
  проверить локально (сборка и запуск jar, чтение секретов из
  переменных окружения, привязка к сетевому интерфейсу), проверено
  вживую — см. ниже. Синтаксис самих юнитов/конфигов — нет.

## Сборка исполняемого jar (`./gradlew bootJar`)

Всё локальное тестирование этой и прошлых сессий шло через
`./gradlew bootRun` — Gradle держит процесс сам. На VPS так не запускают
(systemd должен управлять голым процессом, без Gradle) — нужен
исполняемый fat-jar и `java -jar`. Ни разу не проверялось до 2026-08-09 —
реальный риск, что упаковка ресурсов (Liquibase changelog, `static/`)
вела бы себя иначе внутри jar, чем при запуске из classpath на диске.

Плагин `org.springframework.boot` уже подключён без доп. конфигурации —
`bootJar` работает из коробки, сам находит `PaddlingApplication` как
`Start-Class` (манифест: `Main-Class: ...JarLauncher`, `Start-Class:
ru.egorov.paddling.PaddlingApplication`).

```bash
./gradlew bootJar --offline   # → build/libs/app.jar (~66 МБ)
```

Имя файла зафиксировано (`bootJar { archiveFileName = 'app.jar' }` в
`build.gradle`) — без версии в имени, чтобы `ExecStart` в systemd-юните
не приходилось трогать на каждый релиз.

**Проверено вживую (2026-08-09), не только что jar собрался:**
Postgres поднят (`docker compose`), затем **напрямую**, без Gradle:

```bash
API_KEY=prod-test-api-key-12345 \
ADMIN_USERNAME=deploytest \
ADMIN_PASSWORD=deploytest-password-987 \
JWT_SECRET=prod-test-jwt-secret-must-be-at-least-32-bytes-long-xyz \
java -jar build/libs/app.jar
```

Старт за 3.1 сек, Liquibase отработал (0 новых changesets — схема уже
была), `AdminUserBootstrap` создал именно `deploytest` (не дефолтного
`admin`) — прямое доказательство, что `${VAR:default}` в
`application.yml` реально читает переменные окружения процесса, а не
только дефолты. Дальше через curl и реальный браузер: `GET /api/news` —
200 с данными; логин старым паролем (`change-me`) — `401`, новым (из
env var) — токен; `X-Api-Key: change-me` — `401`, новый ключ (из env
var) — `201`; `/admin` в браузере — вход с `deploytest`/новым паролем,
список новостей, всё как в dev. Статика (`web/`-сборка) и Liquibase
changelog внутри jar подтверждены (`unzip -l`) — `BOOT-INF/classes/
static/...`, `BOOT-INF/classes/db/changelog/...`. Тестовые данные
(новость, пользователь `deploytest`) удалены из БД после проверки.

Вывод: сам jar и переопределение секретов через переменные окружения —
рабочий, проверенный путь для systemd `EnvironmentFile`. Не проверено:
поведение на реальном VPS (другая ОС/архитектура, JRE нужно ставить
отдельно — раньше был Python), сам systemd-юнит (см. "Чего ещё нет").

**Продолжение того же дня — датасорс и сетевой интерфейс.** Пользователь
попросил довести деплой-инфраструктуру до конца ("давай всё сделаем по
порядку"). По ходу — ещё две живые проверки:

- `spring.datasource.*` был захардкожен (`localhost:5432/paddling`,
  `paddling`/`change-me`), без `${VAR:default}` в отличие от
  `app.security.*`. Переведён на `POSTGRES_HOST/PORT/DB/USER/PASSWORD` —
  те же переменные, что уже читают `docker-compose.yml` и
  `deploy/scripts/backup_db.sh` (не заводили отдельный
  `SPRING_DATASOURCE_*`, чтобы не задавать одно и то же под двумя
  именами в проде). Проверено вживую двумя противоположными случаями:
  запуск с намеренно неверным `POSTGRES_PORT` — `Connection refused`,
  приложение падает (доказывает, что переменная реально читается, не
  игнорируется); запуск с дефолтами — старт как обычно, `GET /api/news`
  отвечает.
- **Реальная находка**: без явного `server.address` Tomcat слушает
  `0.0.0.0` — то есть все интерфейсы. На VPS за Nginx-реверс-прокси
  (проксирует на `127.0.0.1:8081`) это означало бы, что `8081` всё
  равно доступен снаружи напрямую, в обход и Nginx, и HTTPS,
  если не закрыт отдельно firewall'ом. Добавлен
  `server.address: ${SERVER_ADDRESS:0.0.0.0}` — на проде `.env`
  выставляет `SERVER_ADDRESS=127.0.0.1`. Проверено вживую не только
  теоретически: `lsof -i :8081` при запуске с `SERVER_ADDRESS=127.0.0.1`
  показал `TCP 127.0.0.1:8081 (LISTEN)`, не `*:8081` — реальное
  подтверждение привязки только к loopback-интерфейсу, а не просто
  "конфиг выглядит правильно".

Дальше — `deploy/` целиком переписан под этот стек (см.
[../deploy/README.md](../deploy/README.md) за подробностями и playbook
"с нуля"): `paddling-app.service` (`java -jar`, `EnvironmentFile` на
общий `.env`), `nginx/paddling.conf` (реверс-прокси на `8081` без
`/static/` — статика внутри jar), `.env.example` (добавлены
Java-секреты), `deploy/scripts/deploy_app.sh` (сборка локально + заливка
на сервер — на VPS не нужен Gradle/JDK, только JRE для запуска готового
jar). На момент написания абзаца выше — не проверялось на реальном
Linux, только синтаксически.

**Реальный первый деплой на VPS (тот же день, 2026-08-09).** Куплен
настоящий сервер (Ubuntu 24.04 LTS, 2 vCPU/2 ГБ) — playbook из
`deploy/README.md` пройден по шагам вживую, не в теории:
`paddling-app.service` реально стартовал через `systemctl start`,
Liquibase накатил все 9 changeset'ов с нуля на чистой БД (2 источника
засеяны), `AdminUserBootstrap` создал `admin`, `GET /api/news` ответил
`[]` — то есть весь путь `systemd → java -jar → Postgres` подтверждён
на настоящем Linux, не только на macOS. Nginx-конфиг тоже встал и
проксирует правильно (`curl -H "Host: ..."` вернул тот же JSON, что и
напрямую на 8081). `ufw` ограничил доступ снаружи до SSH/80/443, как и
задумано.

Единственное, что не успело подтвердиться сразу — HTTPS: домен `.ru`
после покупки не резолвился несколько часов из-за отдельного шага
"идентификация администратора через Госуслуги" у регистратора, никак
не связанного с самими конфигами (подробности и диагностика — в
`deploy/README.md`, врезка в шаге 6). `certbot` ещё не запускался на
момент этой записи — ждём, когда реестр `.ru` реально опубликует
делегацию.

## Тесты

- **`src/test/`** — юнит-тесты, без БД, быстрые (72 теста, `./gradlew test`).
  `FakeNewsRepository`/`FakeSourceRepository` — in-memory реализации
  портов для тестов `NewsService`/`SourceService`.
- **`src/integrationTest/`** — с реальным Postgres, отдельный source set
  (не входит в обычный `./gradlew test`), запускается через
  `./gradlew integrationTest`.
