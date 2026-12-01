# Paddling на VPS

Nginx проксирует запросы к `paddling-go.service` на `127.0.0.1:8081`. Процесс запускается от пользователя `paddling`, обслуживает HTTP API и раздаёт React из `/srv/paddling/go/static`. PostgreSQL и таймер Python-парсера работают отдельно.

## Подготовка Ubuntu

Команды выполняются на VPS из копии репозитория в `/srv/paddling/repo`. Пользователь SSH, который обновляет релизы, должен отличаться от системного пользователя `paddling`.

```bash
sudo apt install postgresql nginx curl util-linux ca-certificates
getent passwd paddling >/dev/null || sudo adduser --system --group --home /srv/paddling paddling
sudo install -d -o root -g root -m 0755 /srv/paddling
deploy_user=$(id -un)
sudo install -d -o "$deploy_user" -m 0755 /srv/paddling/releases
sudo install -d -o paddling -g paddling -m 0700 /var/backups/paddling
sudo install -m 0644 deploy/systemd/paddling-go.service /etc/systemd/system/
sudo systemctl daemon-reload
```

Разреши пользователю обновления две команды через `sudo visudo -f /etc/sudoers.d/paddling-release`. Вместо `deployuser` подставь точный логин. Файлы релиза принадлежат этому пользователю, службе достаточно чтения и запуска.

```sudoers
deployuser ALL=(root) NOPASSWD: /usr/bin/systemctl restart paddling-go.service, /usr/bin/systemctl stop paddling-go.service
```

На новой машине создай роль и базу. Команда `createuser` интерактивно попросит пароль.

```bash
sudo -u postgres createuser --pwprompt paddling
sudo -u postgres createdb --owner=paddling paddling
sudo install -m 0600 -o root -g root .env.example /srv/paddling/.env
sudoedit /srv/paddling/.env
```

При обновлении действующей установки используй существующую БД и файл окружения. В нём должны быть `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `API_KEY`, `JWT_SECRET` (от 32 байт), `ADMIN_USERNAME` и пароль для первого создания администратора `ADMIN_PASSWORD`. Прежние `JWT_SECRET` и `API_KEY` сохраняют доступ редактора и парсера. Сервис сохраняет пароль существующей учётной записи. Параметры `SERVER_ADDRESS=127.0.0.1`, `SERVER_PORT=8081` и `STATIC_DIR=/srv/paddling/go/static` должны совпадать с unit-файлом и Nginx. Приоритет имеют значения из `.env`.

## Миграции PostgreSQL

Перед первым запуском и выпуском с изменениями схемы примени changelog из того же коммита, что и бинарник. На VPS понадобится Liquibase CLI 5.0.2 с PostgreSQL JDBC-драйвером. В примере CLI установлен в `/usr/local/bin/liquibase`. Для установки драйвера в дистрибутив Liquibase используется `lpm add postgresql --global`.

Сначала сделай резервную копию существующей базы. Затем из корня репозитория выполни команды ниже. Путь поиска указывает на `backend/`, а имя changelog остаётся `db/changelog/db.changelog-master.yaml`. Идентификаторы уже выполненных миграций в `DATABASECHANGELOG` сохраняются при переносе со старого бэкенда.

```bash
sudo systemd-run --wait --pipe --collect -p User=paddling \
  -p EnvironmentFile=/srv/paddling/.env /srv/paddling/repo/deploy/scripts/backup_db.sh

sudo systemd-run --wait --pipe --collect -p User=paddling \
  -p EnvironmentFile=/srv/paddling/.env /bin/bash -ec '
    export LIQUIBASE_COMMAND_URL="jdbc:postgresql://${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}"
    export LIQUIBASE_COMMAND_USERNAME="$POSTGRES_USER" LIQUIBASE_COMMAND_PASSWORD="$POSTGRES_PASSWORD"
    exec /usr/local/bin/liquibase --search-path=/srv/paddling/repo/backend \
      update --changelog-file=db/changelog/db.changelog-master.yaml
  '
```

## Первый запуск и переход с прежней службы

Точка входа `/srv/paddling/go` должна быть ссылкой на `releases/current`. На новой машине создай её один раз. Целевой каталог появится при первом деплое.

```bash
sudo ln -s releases/current /srv/paddling/go
```

Если прежняя установка уже содержит **обычный каталог** `/srv/paddling/go` с бинарником и статикой, перенеси его как первый релиз в окно обслуживания. Сначала проверь наличие обоих файлов. Следующие команды предполагают, что имена `release.imported` и `current` свободны.

```bash
(
  set -e
  cd /srv/paddling
  [[ -d go && ! -L go ]]
  [[ -x go/paddling && -s go/static/index.html ]]
  [[ ! -e releases/release.imported && ! -L releases/release.imported ]]
  [[ ! -e releases/current && ! -L releases/current ]]
  sudo systemctl stop paddling-go.service
  sudo mv -T go releases/release.imported
  ln -s release.imported releases/current
  sudo ln -s releases/current go
  sudo -u paddling test -r go/static/index.html
)
```

Если до переноса работала служба Go, её можно сразу запустить на прежней версии командой `sudo systemctl start paddling-go.service`. При прерванном переносе после `mv` бинарник и статика остаются в `releases/release.imported`. Достаточно завершить создание двух ссылок и запустить службу.

При переходе **с Java** оставь установленный старый unit и JAR на диске для возврата. Выполни миграции, затем освободи порт перед включением Go. В этот момент начинается перерыв в обслуживании.

```bash
sudo systemctl disable --now paddling-app.service
```

На машине сборки нужны Go версии из `backend/go.mod`, Node.js 24 с npm и SSH-доступ к VPS. Запусти из корня нужного коммита. Скрипт определяет Linux-архитектуру VPS (amd64 или arm64), собирает `backend/cmd/paddling` и выполняет `npm ci`, `npm run build` во временной копии `web/`. Один архив содержит бинарник и содержимое `web/dist`.

```bash
./deploy/scripts/deploy_app.sh user@vps-host
```

После успешной проверки включи автозапуск на сервере.

```bash
sudo systemctl enable paddling-go.service
systemctl is-active paddling-go.service
curl -fsS http://127.0.0.1:8081/api/news
curl -fsS http://127.0.0.1:8081/api/sources
curl -fsS -o /dev/null http://127.0.0.1:8081/admin
journalctl -u paddling-go.service -n 50 --no-pager
```

## Обновление и откат

Для последующих обновлений используй тот же `deploy_app.sh user@vps-host`. На сервере скрипт полностью распаковывает релиз в отдельный каталог, переключает `releases/current` атомарным переименованием ссылки, перезапускает службу и проверяет API и `/admin`. Параллельные переключения упорядочивает `flock`. Обрыв передачи оставляет старую версию в работе. При ошибке перезапуска или проверки скрипт возвращает предыдущую версию. При неудачном первом запуске он останавливает Go. Диагностика доступна через `journalctl -u paddling-go.service`.

После удачного обновления `releases/previous` указывает на предыдущий релиз. Для ручного отката на VPS выполни от пользователя обновления

```bash
cd /srv/paddling
repo/deploy/scripts/activate_release.sh "$(readlink releases/previous)"
```

Старые каталоги `releases/release.*` сохраняются для ручного отката. Перед очисткой проверь цели `current` и `previous`. Откат приложения использует текущую схему БД. Совместимость с ней нужно учитывать при подготовке миграции.

Если при первом переходе потребуется вернуть Java, используй сохранённые на этом VPS unit и JAR.

```bash
sudo systemctl disable --now paddling-go.service
sudo systemctl enable --now paddling-app.service
curl -fsS http://127.0.0.1:8081/api/news
```

## Nginx и HTTPS

На новом VPS установи конфигурацию и впиши домен в `server_name`. Если рабочий домен уже обслуживает Nginx с TLS и проксирует на `127.0.0.1:8081`, действующая конфигурация подходит для Go.

```bash
sudo install -m 0644 deploy/nginx/paddling.conf /etc/nginx/sites-available/paddling.conf
sudoedit /etc/nginx/sites-available/paddling.conf
sudo ln -s /etc/nginx/sites-available/paddling.conf /etc/nginx/sites-enabled/paddling.conf
sudo nginx -t && sudo systemctl reload nginx
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d paddling.example.com
sudo certbot renew --dry-run
```

## Парсер и резервные копии

Таймер запускает Python-парсер раз в три часа. Ему нужны Python 3.11+, `uv` в `/usr/local/bin/uv`, `BACKEND_BASE_URL=http://127.0.0.1:8081` и `BACKEND_API_KEY`, совпадающий с серверным `API_KEY`. Для новой установки укажи в `/srv/paddling/.env` также `UV_PROJECT_ENVIRONMENT=/srv/paddling/venv` и `UV_CACHE_DIR=/var/cache/paddling/uv`. Если каталог `/srv/paddling/parser` уже настроен, сохрани его.

```bash
sudo install -d -o paddling -g paddling /srv/paddling/venv /var/cache/paddling/uv
sudo ln -s /srv/paddling/repo/parser /srv/paddling/parser  # только при первой установке
sudo -u paddling env UV_PROJECT_ENVIRONMENT=/srv/paddling/venv UV_CACHE_DIR=/var/cache/paddling/uv \
  /usr/local/bin/uv sync --project /srv/paddling/repo --frozen --package paddling-parser
sudo install -m 0644 deploy/systemd/paddling-parser.{service,timer} /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now paddling-parser.timer
systemctl list-timers paddling-parser.timer
journalctl -u paddling-parser.service -n 50 --no-pager
```

Ручной бэкап выполняется командой из раздела миграций. Каталог по умолчанию — `/var/backups/paddling`, срок хранения — 14 дней. Для проверки восстановления создай пустую отдельную базу и подставь имя существующего дампа.

```bash
sudo -u postgres createdb --owner=paddling paddling_restore
sudo systemd-run --wait --pipe --collect -p User=paddling \
  -p EnvironmentFile=/srv/paddling/.env /usr/bin/env POSTGRES_DB=paddling_restore \
  /srv/paddling/repo/deploy/scripts/restore_db.sh /var/backups/paddling/paddling_YYYY-MM-DD_HH-MM-SS.sql.gz
```
