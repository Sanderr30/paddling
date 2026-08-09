# app — бэкенд (Java, луковая архитектура)

Gradle-проект (`ru.egorov.paddling`), не участвует в uv workspace. До
2026-08-07 бэкенд был на Python/FastAPI — полностью рабочая версия
осталась в истории git (см. корневой [README.md](../README.md#статус)).

Архитектурные решения сверены с car dealership pet-проектом пользователя
(тот же онион-стиль) — где отличаются, отличие обозначено явно в коде
комментарием. Общее описание слоёв — в [../docs/architecture.md](../docs/architecture.md).

История разработки (с датами, конкретными командами проверки и
находками по пути) — в [CHANGELOG.md](CHANGELOG.md). Здесь — только то,
что есть сейчас и как оно устроено.

## Быстрый старт

```bash
./gradlew test              # юнит-тесты, офлайн, без БД (72 шт.)
docker compose up -d        # из корня репозитория — поднять Postgres
./gradlew bootRun           # схему создаёт Liquibase сам, при первом запуске на пустой БД
./gradlew integrationTest   # реальный save/find через Spring Data JPA на живом Postgres
./gradlew bootJar           # → build/libs/app.jar, исполняемый fat-jar для деплоя

# Ingest (только parser/) — X-Api-Key:
curl -X POST localhost:8081/api/news -H "X-Api-Key: change-me" -H "Content-Type: application/json" -d '{...}'

# Модерация/CRUD (только человек) — сначала логин, дефолт admin/change-me:
curl -X POST localhost:8081/api/auth/login -H "Content-Type: application/json" -d '{"username":"admin","password":"change-me"}'
# → {"token": "..."} — дальше Authorization: Bearer <token>
```

## `domain/` — ядро, но с JPA-аннотациями прямо на классах

Домен = JPA `@Entity`, как `Car`/`Order` в референсе, а не строгое
разделение domain/ORM. `domain/` не свободен от фреймворка — сознательная
плата за меньше кода и согласованность с референсом.

- **`Entity.java`** — `@MappedSuperclass`, `implements Persistable<UUID>`
  (нужно для upsert через `save<Entity>()` — Spring Data сам решает
  insert/update по `isNew()`, без лишнего `SELECT`), `@Id UUID id`,
  `updatedAt` (`@UpdateTimestamp`). `equals`/`hashCode` переопределены по
  `id` — защита от JPA-ловушки с detached-сущностями в `HashSet`/как
  ключ `Map` (сознательное отличие от референса, где `BaseEntity` их не
  переопределяет).
- **`entities/News.java`**, **`entities/Source.java`** — `@Entity @Table`,
  `@Getter @Setter` (Lombok), `protected` no-arg конструктор (для
  Hibernate) + публичный обычный конструктор. `News.sourceId` —
  типизированный `SourceId`, **не** `@ManyToOne Source` — сознательно,
  против N+1, конвертируется `SourceIdConverter`-ом
  (`@Converter(autoApply = true)`) в обычный UUID-столбец без загрузки
  объекта.
- **`model/Url.java`**, **`model/Slug.java`** — `@Embeddable record`.
  `@AttributeOverride` на каждом использовании — оба поля `News` (`url`,
  `imageUrl`) одного embeddable-типа, иначе коллизия имени колонки.
- **`model/NewsCategory.java`** — `@Enumerated(EnumType.STRING)` +
  `@JdbcTypeCode(SqlTypes.NAMED_ENUM)` — Postgres хранит `category` как
  нативный enum-тип (`news_category`), обычного `@Enumerated(STRING)`
  недостаточно. Значения enum'а в Postgres — заглавными
  (`COMPETITIONS`, ...), совпадают с `Enum.name()` без конвертера.
- **`exceptions/shared/`** — `EntityNotFoundException`,
  `DomainValidationException`, `AuthenticationFailedException`.

## `application/`

- **`abstractions/`** — `NewsRepository`, `SourceRepository`,
  `AdminUserRepository`, `Notifier` (для бота, пока не реализован).
  `save<Entity>()` — один метод-upsert.
- **`dto/RawNewsItem.java`** — то, что прислал парсер, `record`.
- **`services/NewsService.java`** — один сервис, несколько методов
  (`saveParsedNews`, `listPublishedNews`, `listAllNews`, `publishNews`,
  `unpublishNews`, `updateNews`). `@Service`, синхронный. Зависит и от
  `SourceRepository` — `saveParsedNews` проверяет, что переданный
  `sourceId` ссылается на реально существующий `Source`, иначе
  `EntityNotFoundException` (после дедупа по `url`, не до).
- **`services/SourceService.java`** — `listActiveSources`/
  `listAllSources` + `createSource`/`updateSource`/`activateSource`/
  `deactivateSource`. `createSource` проверяет дубликат `slug`
  (`DomainValidationException`); `updateSource` проверяет непустое имя —
  `Source.setName()` (Lombok) этого не делает.
- **`services/AdminAuthService.java`** — логин: проверяет пароль
  (`passwordEncoder.matches`), выдаёт JWT. Единственное место в
  `application/`, напрямую использующее класс из `infrastructure/`
  (`JwtService`) — заводить порт ради одного вызывающего не показалось
  оправданным, сознательное отступление от направления зависимостей.

## `infrastructure/persistence/` — Spring Data JPA слой

- **`repositories/{NewsJpaRepository,SourceJpaRepository}.java`** —
  `extends JpaRepository<Entity, UUID>`. Кастомные finder'ы через
  derived query methods.
- **`adapters/{NewsRepositoryAdapter,SourceRepositoryAdapter}.java`** —
  `@Component`, реализуют порты из `application/abstractions`, оборачивая
  JPA-репозитории. `findPublished(category, limit, offset)` переводит
  `limit/offset` в Spring Data `Pageable`
  (`PageRequest.of(offset / limit, limit)`) — offset должен быть кратен
  limit (постраничная выдача), произвольный offset так не поддержать
  без ручного `LIMIT/OFFSET` в `@Query`.

## `db/changelog/` — Liquibase-миграции (схему ведёт Java)

`ddl-auto: none` — Liquibase единственный источник правды о схеме,
Hibernate её больше не проверяет и не создаёт.

- **`001-create-sources-and-news-tables.sql`** — таблицы, индексы, FK
  `news.source_id → sources.id ON DELETE RESTRICT`, enum `news_category`
  сразу с верхним регистром значений.
- **`002-seed-sources.sql`** — стартовые источники (`rusraftfed`,
  `skitalets-vodnyy-turizm`).
- **`003-create-admin-users-table.sql`** — таблица `admin_users`, строка
  не сидируется миграцией (заводится динамически, см.
  `AdminUserBootstrap` ниже).
- Формат — "formatted SQL" (`--liquibase formatted sql` +
  `--changeset author:id`), не декларативный YAML/XML — ради точного
  контроля над DDL (нативный Postgres enum плохо ложится на абстрактные
  change types) и читаемости диффа.

### `db/schema.dbml` — визуальная диаграмма схемы

**Не источник правды** — им остаётся Liquibase changelog, `.dbml`
только для чтения глазами (например, вставить в
[dbdiagram.io](https://dbdiagram.io)) и не обновляется автоматически —
менять руками при изменении схемы.

## `presentation/` — Spring REST

- **`controllers/NewsController.java`** — `@RestController
  @RequestMapping("/api/news") @RequiredArgsConstructor`.
  `GET /api/news` (query-параметры `category`/`limit`/`offset`),
  `GET /api/news/all` (и опубликованное, и скрытое — `ROLE_ADMIN`),
  `POST /api/news` (ingest — сюда пишет `parser/`, `ROLE_SERVICE`),
  `POST /api/news/{id}/publish`, `POST /api/news/{id}/unpublish`,
  `PUT /api/news/{id}` (правит `title`/`category`/`summary`/`imageUrl`,
  не `url`/`sourceId`/`publishedAt` — `url` участвует в дедупе, менять
  его тут значило бы разрешить незаметно "переселить" новость).
- **`controllers/SourceController.java`**:
  ```
  GET    /api/sources           → активные, публичный
  GET    /api/sources/all       → и активные, и деактивированные — ROLE_ADMIN
  POST   /api/sources           → создать — ROLE_ADMIN
  PUT    /api/sources/{id}      → обновить name/baseUrl (полная замена) — ROLE_ADMIN
  POST   /api/sources/{id}/activate    → ROLE_ADMIN
  POST   /api/sources/{id}/deactivate  → ROLE_ADMIN
  ```
  Осознанно нет `DELETE` — `news.source_id` на `ON DELETE RESTRICT`,
  реальное удаление почти всегда упёрлось бы в привязанные новости;
  `deactivate` — практический аналог (данные не теряются).
- **`controllers/AuthController.java`** — `POST /api/auth/login`,
  единственный публичный `POST` во всём API.
- **`dto/`** — плоские DTO для запросов/ответов, `NewsIngestRequest`
  (`title`/`url`/`category`/`publishedAt`/`summary`/`imageUrl`/
  `sourceId`) защищён Bean Validation (`@NotBlank`/`@NotNull`, кроме
  `summary`/`imageUrl` — оба опциональны по домену).
- **`mappers/`** — **MapStruct** (`@Mapper(componentModel = "spring")`),
  не ручной маппинг. `category` в ответах явно замаплен на
  `category.value` (строчными, `"routes"`), не на дефолтный
  `Enum.name()` (`"ROUTES"`).
- **`exceptionhandling/GlobalExceptionHandler.java`** —
  `@RestControllerAdvice`: `EntityNotFoundException → 404`,
  `DomainValidationException → 400`, `AuthenticationFailedException →
  401`, `MethodArgumentNotValidException → 400` (Bean Validation) — все
  с телом `{message, time}`, единая граница API.

## `infrastructure/security/` — авторизация write-эндпоинтов

Два независимых механизма аутентификации в одном security filter chain:

- **`ApiKeyAuthFilter.java`** — `OncePerRequestFilter`, сверяет заголовок
  `X-Api-Key` с `app.security.api-key` (`${API_KEY:change-me}`).
  Сравнение через `MessageDigest.isEqual`, не `String.equals()` —
  защита от timing-атаки. Даёт `ROLE_SERVICE`, годится только на
  `POST /api/news` (работа `parser/`).
- **`JwtAuthFilter.java`** — проверяет `Authorization: Bearer <jwt>`,
  при валидном токене даёт `ROLE_ADMIN`. `JwtService` — самовыпущенный
  JWT (HS256, библиотека `jjwt`, не `spring-security-oauth2-jose` — та
  экосистема заточена под внешние JWK-эндпоинты, которых у нас нет).
  `app.security.jwt-secret`, токен живёт 12 часов.
- **`SecurityConfig.java`** — `GET /api/**` и статика (`/`, `/assets/**`,
  `/admin`) публичны, `/error` тоже (иначе форвард на несуществующий
  статический файл ловил бы общее правило и отдавал 401 вместо 404).
  Правила через `hasAuthority(...)`, не общий `authenticated()` — иначе
  ключ `parser/` годился бы и на модерацию. `CSRF` выключен,
  `SessionCreationPolicy.STATELESS`.
- **`AdminUser`/`AdminUserBootstrap`** (`domain/entities/`,
  `infrastructure/security/`) — единственная роль "админ", ни ролей, ни
  регистрации нет и не планируется (см. "Чего ещё нет"). Аккаунт
  заводится сам при первом старте из `ADMIN_USERNAME`/`ADMIN_PASSWORD`,
  если ещё не существует — не трогает уже существующий (иначе руками
  смененный пароль слетал бы на дефолтный при каждом рестарте).
- **`ApiKeyAuthEntryPoint.java`** — тот же формат `{message, time}`, что
  и `GlobalExceptionHandler`, вместо голого 401/403 от Spring Security.
- **`PaddlingApplication.java`** — `@SpringBootApplication(exclude =
  UserDetailsServiceAutoConfiguration.class)`: без этого Spring Boot
  заводит дефолтного in-memory пользователя с рандомным паролем и шумит
  им в логе, хотя `httpBasic`/`formLogin` выключены.

## `src/main/resources/static/` — собранный фронтенд, не исходники

Исходники веб-страницы — отдельный проект, [../web/](../web/README.md)
(React + Vite). `src/main/resources/static/` — **build-артефакт**
(`npm run build` в `web/` кладёт готовые файлы прямо сюда,
`vite.config.js` → `build.outDir`), не редактируется руками. Spring Boot
отдаёт их как есть (`WelcomePageHandlerMapping`), без Thymeleaf.

⚠️ Если меняете `web/` — не забудьте `npm run build` и закоммитить
результат вместе с исходниками: `./gradlew bootRun`/`bootJar` сам
фронтенд не пересобирает (Node не подключён к Gradle-сборке, сознательно
— не ради небольшого проекта тащить ещё один плагин). Коммитим
собранное, а не `.gitignore`, чтобы `git clone && ./gradlew bootRun` без
`web/` работал сразу.

## Сборка исполняемого jar

```bash
./gradlew bootJar --offline   # → build/libs/app.jar (~66 МБ)
```

Плагин `org.springframework.boot` подключён без доп. конфигурации —
`bootJar` сам находит `PaddlingApplication` как `Start-Class` (манифест:
`Main-Class: ...JarLauncher`). Имя файла зафиксировано
(`bootJar { archiveFileName = 'app.jar' }` в `build.gradle`) — без
версии, чтобы `ExecStart` в systemd-юните не приходилось трогать на
каждый релиз.

Деплой на VPS — см. [../deploy/README.md](../deploy/README.md).

## Чего ещё нет

- Ролей несколько уровней (например "модератор" отдельно от
  "супер-админа") нет — только один аккаунт с одной ролью `ROLE_ADMIN`.
  Осознанное упрощение под текущий масштаб ("один админ"), не забытое —
  колонки `role` в `admin_users` нет вообще, `JwtAuthFilter` жёстко
  присваивает `ROLE_ADMIN` любому валидному токену.
- `bot/` (Python) не начат.
- `parser/` на VPS ещё не развёрнут — на живом сайте пока только 2
  источника, новостей нет.
- Бэкапы БД по cron на сервере не подключены (скрипт готов,
  `deploy/scripts/backup_db.sh`).
- Testcontainers не подключён — `integrationTest` идёт на уже поднятый
  `docker-compose`, не на одноразовый контейнер (часть транзитивных
  jar'ов `testcontainers-bom` не была в офлайн-кэше на момент
  написания).

## Тесты

- **`src/test/`** — юнит-тесты, без БД, быстрые (72 теста,
  `./gradlew test`). `FakeNewsRepository`/`FakeSourceRepository` —
  in-memory реализации портов для тестов `NewsService`/`SourceService`.
- **`src/integrationTest/`** — с реальным Postgres, отдельный source set
  (не входит в обычный `./gradlew test`), запускается через
  `./gradlew integrationTest`.
