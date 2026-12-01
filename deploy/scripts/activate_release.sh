#!/usr/bin/env bash
# На VPS: ./activate_release.sh release.XXXXXXXX
set -euo pipefail

if [[ $# != 1 || ! $1 =~ ^release\.[[:alnum:]_-]+$ ]]; then
  echo "Укажите имя каталога релиза из /srv/paddling/releases" >&2
  exit 1
fi
release=$1
cd /srv/paddling/releases
exec 9>.deploy.lock
flock -x 9

if [[ $(readlink ../go || true) != releases/current ]]; then
  echo "Сначала настройте ссылку /srv/paddling/go по deploy/README.md" >&2
  exit 1
fi
test -x "$release/paddling" && test -s "$release/static/index.html" || {
  echo "Неполный релиз: $release" >&2
  exit 1
}

old=
if [[ -L current ]]; then
  old=$(readlink current)
  if [[ ! $old =~ ^release\.[[:alnum:]_-]+$ || ! -x $old/paddling || ! -s $old/static/index.html ]]; then
    echo "Проверьте ссылку releases/current и файлы предыдущего релиза" >&2
    exit 1
  fi
elif [[ -e current ]]; then
  echo "releases/current должен быть символьной ссылкой" >&2
  exit 1
fi

switch=$(mktemp -d .switch.XXXXXXXX)
point_to() {
  ln -s -- "$1" "$switch/link" || return 1
  mv -Tf -- "$switch/link" "$2"
}

unit=paddling-go.service
healthy() {
  local attempt
  for ((attempt=0; attempt<12; attempt++)); do
    if systemctl is-active --quiet "$unit" &&
       curl -fsS --max-time 3 -o /dev/null http://127.0.0.1:8081/api/news &&
       curl -fsS --max-time 3 -o /dev/null http://127.0.0.1:8081/admin; then
      return 0
    fi
    sleep 1
  done
  return 1
}

pending=false
finish() {
  local status=$?
  trap - EXIT HUP INT TERM
  if [[ $pending == true ]]; then
    echo "Релиз $release не подтверждён." >&2
    if [[ -n $old ]]; then
      rm -f -- "$switch/link"
      if point_to "$old" current && sudo -n systemctl restart "$unit" && healthy; then
        echo "Восстановлен предыдущий релиз $old." >&2
      else
        echo "Проверьте releases/current и journalctl -u $unit." >&2
      fi
    else
      rm -f -- current
      sudo -n systemctl stop "$unit" || echo "Остановите $unit вручную." >&2
    fi
  fi
  rm -rf -- "$switch"
  exit "$status"
}
trap finish EXIT
trap 'exit 1' HUP INT TERM

pending=true
point_to "$release" current
sudo -n systemctl restart "$unit"
healthy
if [[ -n $old && $old != "$release" ]]; then
  point_to "$old" previous
fi
pending=false
echo "Активирован $release."
