# app — бэкенд (Java, луковая архитектура)

Gradle-проект (`ru.egorov.paddling`), не участвует в uv workspace. До
2026-08-07 бэкенд был на Python/FastAPI — полностью рабочая версия осталась
в истории git (см. корневой [README.md](../README.md#статус)).

Архитектурные решения сверены с car dealership pet-проектом пользователя
(тот же онион-стиль) — где отличаются, отличие обозначено явно в коде
комментарием. Общее описание слоёв — в [../docs/architecture.md](../docs/architecture.md).

## Быстрый старт

```bash
./gradlew test    # компилирует и прогоняет все тесты (30 шт., офлайн)
```

## `src/main/java/ru/egorov/paddling/domain/` — ядро, чистая бизнес-модель

Ничего не знает про Spring, JPA, HTTP.

- **`Entity.java`** — базовый класс, `UUID id` (не generic — как ваш
  `BaseEntity`). ⚠️ Одно сознательное отличие от `BaseEntity`: `equals`/
  `hashCode` переопределены по `id` (у вас — нет). Без этого сущность в
  `HashSet`/как ключ `Map` сравнивается по ссылке — классическая
  JPA-ловушка с detached-сущностями.
- **`entities/News.java`**, **`entities/Source.java`** — `@Getter @Setter`
  (Lombok, как `Car`/`Order` у вас), `protected` no-arg конструктор (под
  будущий Hibernate) + **публичный** обычный конструктор (id генерирует
  вызывающий код через `NewsId.newId()`/`SourceId.newId()`, не сама
  сущность — как `Car`/`Order` у вас). Явные бизнес-методы поверх общих
  сеттеров: `publish()`/`unpublish()`, `activate()`/`deactivate()`.
  `News.sourceId` — типизированный `SourceId`, **не** ссылка на весь
  `Source` (у вас `Order.client` — ссылка на весь `User` через
  `@ManyToOne`) — сознательно, чтобы не словить N+1, как `Car.carModel`
  без `@Fetch(FetchMode.JOIN)`/`@EntityGraph`.
- **`model/Url.java`**, **`model/Slug.java`** — value objects как Java
  `record` с валидацией в compact constructor.
- **`model/id/NewsId.java`**, **`model/id/SourceId.java`** — типизированные
  ID (`record NewsId(UUID idValue)` + `newId()`), как ваши `CarId`/`OrderId`
  — не путать `NewsId`/`SourceId` местами на уровне компилятора.
- **`model/NewsCategory.java`** — enum, фиксированный набор (не отдельная
  таблица/сущность).
- **`exceptions/shared/`** — **всего два** класса, как у вас:
  `EntityNotFoundException`, `DomainValidationException`, оба напрямую
  `extends RuntimeException`, без общего абстрактного предка, без
  дополнительных полей — конкретика передаётся строкой сообщения.

## `src/main/java/ru/egorov/paddling/application/`

- **`abstractions/`** — порты как обычный Java `interface`:
  `NewsRepository`, `SourceRepository`, `NewsSource` (для парсера),
  `Notifier` (для бота). `save<Entity>()` — **один метод-upsert** (не
  раздельные add/update), как ваш `saveCar`/`saveOrder`; конкретная
  реализация (JPA, когда appears) сама решит insert или update через
  `Persistable`/`isNew()`, как в вашем `BaseEntity`. `findById` — не
  entity-prefixed (как большинство ваших репозиториев; `CarRepository.
  findCarById` — исключение в вашем же коде, не повторяю).
- **`dto/RawNewsItem.java`** — сырые данные от парсера, `record`.
- **`services/NewsService.java`** — **один класс на несколько методов**
  (`saveParsedNews`, `listPublishedNews`, `publishNews`, `unpublishNews`),
  как ваш `OrderService`/`CarCatalogService` — не по классу на метод.
  `@Service` (Spring). Пока синхронный — без async/await, блокирующая
  модель, как в Spring MVC.

## Чего ещё нет

- **`infrastructure/`** — JPA-сущности/репозитории под `schema.dbml`.
  Открытый вопрос: домен = JPA `@Entity` в одном классе (как `Car.java` у
  вас) или отдельные JPA-модели + маппинг (как было в Python-версии) —
  обсуждали именно этот вопрос на Python, там выбрали строгое разделение;
  в Java, где сам паттерн у вас "domain = Entity", возможно, лучше
  повторить его.
- **`presentation/`** — Spring REST-контроллеры.
- Spring Boot main-класс/`@SpringBootApplication` ещё не добавлен —
  зависимости (`spring-boot-starter-web`, `spring-boot-starter-data-jpa`,
  `spring-boot-starter-validation`, PostgreSQL-драйвер) уже в
  `build.gradle`, но сервис пока не запускается — только код с бизнес-логикой.

## Тесты

`src/test/java/...` зеркалит `src/main/`. `FakeNewsRepository` (в
`application/services/`) — in-memory `NewsRepository` для тестов
`NewsService` без БД. Тесты сгруппированы через `@Nested` по операции
(`SaveParsedNews`, `PublishUnpublish`, `ListPublishedNews`) — один
тест-класс на сервис, как и сам сервис объединяет несколько use case'ов.
