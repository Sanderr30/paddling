# app — журнал разработки

Хронологический список того, что сделано и как проверено. Для "что тут
есть и как устроено сейчас" — [README.md](README.md); здесь — история,
с датами, конкретными командами проверки и находками по пути.

## 2026-08-09

- **`db/schema.dbml` восстановлен.** Был в Python-эпохе, потерялся при
  переходе на Java (`68155f0`), не восстанавливался до этого дня —
  реальный пробел, не намеренное решение. Пересоздан под текущую живую
  схему (`sources`/`news`/`admin_users`).
- **`spring.datasource.*` параметризован** через `POSTGRES_HOST/PORT/DB/
  USER/PASSWORD` (были захардкожены). Проверено вживую: заведомо неверный
  `POSTGRES_PORT` → `Connection refused`, приложение падает (значит
  переменная реально читается); дефолты → нормальный старт.
- **Реальная находка**: без явного `server.address` Tomcat слушает
  `0.0.0.0` — все интерфейсы, а не только `localhost`. За Nginx на VPS
  это означало бы прямой доступ к `8081` снаружи, в обход Nginx и HTTPS.
  Добавлен `server.address: ${SERVER_ADDRESS:0.0.0.0}`, на проде
  `.env` ставит `127.0.0.1`. Подтверждено `lsof -i :8081` →
  `TCP 127.0.0.1:8081 (LISTEN)`, не `*:8081`.
- **Собран и проверен исполняемый jar** (`./gradlew bootJar`, имя
  зафиксировано на `app.jar` в `build.gradle`). Запущен напрямую,
  без Gradle: `java -jar app.jar` с секретами через переменные
  окружения (`API_KEY`/`ADMIN_USERNAME`/`ADMIN_PASSWORD`/`JWT_SECRET`
  — намеренно не дефолтные значения). Старт 3.1 сек, Liquibase
  отработал, `AdminUserBootstrap` создал именно переданного через env
  var пользователя (не дефолтного `admin`) — доказательство, что
  `${VAR:default}` реально читает окружение процесса. `GET /api/news`,
  логин, `X-Api-Key` — всё проверено curl'ом и в браузере со старыми
  (должны падать) и новыми (должны работать) значениями секретов.
  Статика и Liquibase changelog внутри jar подтверждены `unzip -l`.
- **`deploy/` переписан под Java**: `paddling-app.service` (`java -jar`,
  `EnvironmentFile` на общий `.env`), `nginx/paddling.conf`
  (реверс-прокси на `8081`, без `/static/` — статика внутри jar),
  `.env.example` (добавлены Java-секреты), `deploy/scripts/
  deploy_app.sh` (сборка локально + заливка на сервер).
- **Первый реальный деплой на VPS** (Ubuntu 24.04 LTS, 2 vCPU/2 ГБ) —
  playbook из `deploy/README.md` пройден по шагам вживую, не в теории:
  `paddling-app.service` реально стартовал через `systemctl start`,
  Liquibase накатил все 9 changeset'ов с нуля на чистой БД (2 источника
  засеяны), `AdminUserBootstrap` создал `admin`, `GET /api/news`
  ответил `[]`. Nginx-конфиг встал и проксирует правильно (`curl -H
  "Host: ..."` вернул тот же JSON, что и напрямую на 8081). `ufw`
  ограничил доступ снаружи до SSH/80/443.
- Куплен `.ru`-домен для HTTPS — DNS не резолвился почти 2 часа. Диагностика
  дошла до конкретной причины: WHOIS (`whois.tcinet.ru`) показывал
  `state: VERIFIED, DELEGATED` заметно раньше, чем сама зона `.ru`
  реально начала отдавать NS-запись для домена (проверялось напрямую
  запросом `type=NS`, не только `A`, через два независимых DoH-резолвера
  — расхождение между WHOIS-базой реестра и публикацией в зоне, не
  наша сторона; подробности и диагностика — в `deploy/README.md`).
  Разрешилось само.
- **`certbot --nginx -d rafting-news.ru` запущен и отработал успешно** —
  сайт полностью работает на `https://rafting-news.ru`, сертификат
  Let's Encrypt подтверждён вживую (`curl` показывает `ssl_verify_
  result: 0`), автопродление настроено самим certbot.

## 2026-08-08

- **Bean Validation на границе HTTP.** Реальная находка при сверке с
  car dealership pet-проектом: `spring-boot-starter-validation` был
  подключён с самого начала, но не использовался нигде — `POST
  /api/news` без `publishedAt`/`sourceId` падал не в понятный 400, а
  в сырой 500 от `NOT NULL`-ограничения БД. Добавлены `@NotBlank`/
  `@NotNull` на `NewsIngestRequest`/`SourceCreateRequest`/
  `SourceUpdateRequest` + `GlobalExceptionHandler.
  handleInvalidRequestBody` (`MethodArgumentNotValidException`).
  14 новых тестов (без Spring-контекста — чистый Jakarta Validation
  API). Проверено вживую: `POST /api/news` без `publishedAt`/`sourceId`
  — было 500, стало `400 {"message": "publishedAt: ...; sourceId: ..."}`
  ; валидный запрос по-прежнему 201. 58 юнит-тестов, всё зелёное.
- **`sourceId` — проверка существования, не только `@NotNull`.**
  Bean Validation не умеет ходить в БД — добавлена бизнес-проверка в
  `NewsService.saveParsedNews` (`sourceRepository.findById`,
  `EntityNotFoundException` → 404), после дедупа по `url`, не до.
  Проверено вживую: случайный `sourceId` — было 500 на FK-нарушении,
  стало `404 {"message": "Источник ... не найден"}`. 60 юнит-тестов.
- **Полный CRUD для источников** (`POST`/`PUT`/`activate`/`deactivate`
  в `SourceController`) — раньше источник заводился только
  Liquibase-миграцией. Осознанно нет `DELETE` (`news.source_id ON
  DELETE RESTRICT`) — `deactivate` как практический аналог. Проверено
  вживую: создание без ключа → 401, с ключом → 201, дубликат `slug` →
  400, `PUT` меняет `name`/`baseUrl`, `deactivate`/`activate` —
  рабочий цикл. 44 юнит-теста.
- **Логин и JWT для `/admin`.** Пользователь попросил "полноценный
  логин" вместо общего `X-Api-Key`. Выбран гибрид (был явный вопрос
  через `AskUserQuestion`): `X-Api-Key` остаётся только для `parser/`
  (сузился до `POST /api/news`, роль `ROLE_SERVICE`), JWT — для
  человека в `/admin` (роль `ROLE_ADMIN`). Новое: `AdminUser` +
  `AdminUserBootstrap` (создаёт единственный аккаунт при первом
  старте, не Liquibase-сид), `JwtService` (свой HS256, не
  `spring-security-oauth2-jose`), `JwtAuthFilter`, `AuthController`
  (`POST /api/auth/login`). Проверено вживую: неверный пароль → 401;
  верный → токен; разделение ролей подтверждено в обе стороны — JWT
  не работает на `POST /api/news` (нужен `ROLE_SERVICE`), `X-Api-Key`
  не работает на `GET /api/news/all` (нужен `ROLE_ADMIN`). 67 юнит- +
  1 интеграционный тест.
- **`PUT /api/news/{id}` — редактирование.** Раньше в админке можно
  было только скрыть/показать новость. Правит `title`/`category`/
  `summary`/`imageUrl`, не `url`/`sourceId`/`publishedAt` (сознательно
  — `url` участвует в дедупе). Проверено вживую: без токена → 401,
  `X-Api-Key` вместо JWT → 403, валидный JWT реально меняет новость,
  пустой `title` → 400. 72 юнит-теста.

## 2026-08-07

- **Java-порт бэкенда с Python/FastAPI.** `domain/` получил JPA-
  аннотации прямо на классах ("вариант А" — домен = `@Entity`, как
  референсный car dealership проект, не строгое разделение domain/ORM
  как было в Python-версии). Реальная находка: Postgres хранит
  `category` как нативный enum, `@Enumerated(STRING)` один не работает
  — нужен `@JdbcTypeCode(NAMED_ENUM)`; попытка добавить `@Convert`
  поверх роняла Spring context, решили переводом значений enum'а в
  Postgres в верхний регистр вместо конвертера.
- **Liquibase-миграции** — до этого таблицы существовали только
  потому, что их когда-то создал Python/Alembic, своих миграций не
  было. `ddl-auto` переключён с `validate` на `none`. Проверено
  дважды: одноразовый Postgres с нуля (схема поднялась сама) и
  пересоздание реальной dev-БД с восстановлением данных из дампа.
- **`infrastructure/security/` — авторизация write-эндпоинтов.**
  Раньше `POST /api/news`/`publish`/`unpublish` были открыты всем.
  Закрыто `X-Api-Key` (`ApiKeyAuthFilter`, сравнение через
  `MessageDigest.isEqual` против timing-атак). Реальная находка:
  несуществующий статический файл (404) форвардится Spring Boot на
  `/error`, без explicit `permitAll()` там он получал 401 вместо 404.
  Проверено вживую: полный цикл `parser/` против живого `bootRun` — 6
  материалов с rusraftfed.ru, все `POST` → 201, повторный прогон не
  создал дубликатов.
- **Админ-панель** (`GET /api/news/all` + `web/`) — `GET /api/news`
  отдавал только опубликованное, снятую с публикации новость неоткуда
  было найти и вернуть обратно. Добавлен незащищённый по published
  список + `SpaController` (иначе прямой переход на `/admin` без
  `index.html` на `/` получал бы 404). Проверено вживую в браузере:
  форма ключа → список 6 новостей → скрыл одну → пропала с публичной
  `/` → вернул обратно.

См. также [../README.md](../README.md) за общей историей проекта и
[../docs/architecture.md](../docs/architecture.md) за архитектурой.
