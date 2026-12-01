# Go-бэкенд Paddling

Go API обслуживает публичную ленту, панель редактора, запросы парсера и статические файлы React. UI и API используют один origin.

## Устройство сервиса

Один процесс принимает HTTP-запросы и использует один пул соединений с PostgreSQL. В `internal/app/routes.go` видно, какой сценарий и какой репозиторий обслуживают каждый маршрут.

- `internal/controller` переводит HTTP-запросы в вызовы сценариев и формирует ответы.
- `internal/usecase` содержит правила импорта, модерации, управления источниками, входа и загрузки изображений. Интерфейсы хранилищ и внешних клиентов определены рядом со сценариями, которые их вызывают.
- `internal/entity` содержит модели новостей и источников. `internal/repository` переводит строки PostgreSQL в эти модели. Адаптеры в `internal/adapter` загружают изображения по HTTP, выпускают и проверяют JWT и хешируют пароли через bcrypt.

Именованные запросы находятся в [internal/repository/queries](internal/repository/queries). sqlc генерирует для них типизированные Go-методы под pgx/v5 по той же схеме Liquibase, которая применяется при запуске. Сгенерированный пакет входит в репозиторий. После изменения запроса или миграции выполните из каталога `backend/` со сборочной версией sqlc v1.31.1

```sh
sqlc generate
sqlc diff
go test ./...
```

## Локальный запуск в Docker

Из корня репозитория запустите PostgreSQL, миграции и приложение одной командой. Для сборки нужен Docker Compose с BuildKit и поддержкой дополнительных контекстов сборки (Compose 2.17+).

```sh
docker compose --profile go up --build -d
docker compose --profile go ps -a
```

Команда открывает [ленту](http://127.0.0.1:8081/), [панель редактора](http://127.0.0.1:8081/admin) и [список источников](http://127.0.0.1:8081/api/sources). По умолчанию локальный вход — `admin` / `change-me`. Параметры можно переопределить переменными окружения или в корневом `.env` по образцу `.env.example`. `SERVER_PORT` задаёт опубликованный порт API, `POSTGRES_PORT` — порт PostgreSQL на хосте.

Сервис `migrate` ждёт готовности PostgreSQL и однократно запускает Liquibase. Успешный результат — `Exited (0)`; после него стартует `api`. При ошибке смотрите `docker compose --profile go logs migrate`. Профиль по умолчанию запускает только PostgreSQL. Чтобы остановить локальные контейнеры, сохранив данные, выполните `docker compose --profile go down`.

## Запуск без Docker

Понадобятся Go 1.26+, Node.js 24 с npm и доступная база PostgreSQL. Из корня репозитория задайте параметры подключения и соберите интерфейс:

```sh
export POSTGRES_HOST=127.0.0.1 POSTGRES_PORT=5432 POSTGRES_DB=paddling
export POSTGRES_USER=paddling POSTGRES_PASSWORD=change-me
export API_KEY=change-me ADMIN_USERNAME=admin ADMIN_PASSWORD=change-me
export JWT_SECRET=change-me-change-me-change-me-change-me-dev-only
export SERVER_ADDRESS=127.0.0.1 SERVER_PORT=8081
cd web
npm ci
npm run build -- --outDir ../backend/.local/static
cd ../backend
export STATIC_DIR="$PWD/.local/static"
```

На пустой базе перед первым запуском примените схему локальным Liquibase CLI 5.0.2 с драйвером PostgreSQL. Драйвер для CLI можно установить командой `lpm add postgresql --global`. Из каталога `backend/`:

```sh
export LIQUIBASE_COMMAND_URL="jdbc:postgresql://${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}"
export LIQUIBASE_COMMAND_USERNAME="$POSTGRES_USER"
export LIQUIBASE_COMMAND_PASSWORD="$POSTGRES_PASSWORD"
liquibase --search-path=../app/src/main/resources update --changelog-file=db/changelog/db.changelog-master.yaml
```

Если схема уже актуальна, в том числе после запуска Java-версии, запустите API напрямую:

```sh
go run ./cmd/paddling
```

Для отдельной сборки используйте `go build ./cmd/paddling`. Liquibase читает те же SQL changeset из `app/src/main/resources/db/changelog/`, что и Spring Boot. В обоих вариантах относительные пути в `databasechangelog.filename` начинаются с `db/changelog/`. Повторный `update` сверяет журнал изменений и применяет только новые миграции.

## Проверка

Из каталога `backend/` выполните `go test -race ./...` и `go vet ./...`. Тест `TestLayerDependencies` проверяет граф импортов. Например, он завершится с ошибкой, если контроллер начнёт использовать PostgreSQL-репозиторий или сценарий входа получит зависимость от JWT-библиотеки. Чтобы проверить весь путь от HTTP до PostgreSQL и одновременный импорт одной новости, передайте строку подключения к тестовой базе в `TEST_DATABASE_URL`. Роли базы нужны права создавать и удалять схемы. Каждый интеграционный тест создаёт отдельную схему, применяет SQL-миграции и удаляет её при завершении.

Прокси изображений принимает файлы размером до 8 МиБ. Изображения большего размера получают HTTP 400.
