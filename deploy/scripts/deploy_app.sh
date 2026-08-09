#!/usr/bin/env bash
# Собирает app/ локально и заливает готовый jar на VPS — обычный путь
# обновления бэкенда (см. deploy/README.md, "Обновление app/"). На
# сервере нужен только JRE, не Gradle/JDK: сборка всегда идёт здесь,
# не на слабом VPS.
#
# Использование:
#   ./deploy/scripts/deploy_app.sh user@vps-host
#
# Предполагает: на сервере уже есть /srv/paddling/app/build/libs/ (см.
# playbook в deploy/README.md, "Настройка VPS с нуля") и установлен
# deploy/systemd/paddling-app.service; пользователь user имеет право
# sudo systemctl restart paddling-app без пароля (либо запускать этот
# скрипт под пользователем, у которого это право есть).
#
# ⚠️ Не проверено на реальном VPS (написано и проверено только по частям:
# сборка jar — да, вживую; сам перенос+перезапуск на Linux — нет, нет
# доступа к реальному серверу на момент написания).

set -euo pipefail

if [ $# -ne 1 ]; then
  echo "Использование: $0 user@vps-host" >&2
  exit 1
fi

REMOTE="$1"
REMOTE_JAR_DIR="/srv/paddling/app/build/libs"

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
app_dir="$script_dir/../../app"
jar_path="$app_dir/build/libs/app.jar"

echo "==> Собираю jar (./gradlew bootJar)…"
(cd "$app_dir" && ./gradlew bootJar)

if [ ! -f "$jar_path" ]; then
  echo "Ошибка: $jar_path не появился после сборки — проверьте archiveFileName в build.gradle" >&2
  exit 1
fi

echo "==> Заливаю $jar_path на $REMOTE:$REMOTE_JAR_DIR/…"
scp "$jar_path" "$REMOTE:$REMOTE_JAR_DIR/app.jar.new"
# Переименование одним атомарным mv — не оставляем сервис на секунду без
# файла и не рискуем перезапуститься на частично залитом jar, если scp
# оборвётся на середине.
ssh "$REMOTE" "mv $REMOTE_JAR_DIR/app.jar.new $REMOTE_JAR_DIR/app.jar"

echo "==> Перезапускаю paddling-app…"
ssh "$REMOTE" "sudo systemctl restart paddling-app"

echo "==> Жду 5 секунд и проверяю статус…"
sleep 5
ssh "$REMOTE" "systemctl is-active paddling-app && curl -sf -o /dev/null -w 'GET /api/news -> %{http_code}\n' http://127.0.0.1:8081/api/news"

echo "==> Готово. Логи: ssh $REMOTE journalctl -u paddling-app -n 50 --no-pager"
