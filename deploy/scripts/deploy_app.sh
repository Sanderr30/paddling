#!/usr/bin/env bash
# Собирает Go и React на машине разработчика и передаёт один релиз на VPS.
set -euo pipefail

if [[ $# != 1 || -z $1 || $1 == -* ]]; then
  echo "Использование: $0 user@vps-host" >&2
  exit 1
fi

remote=$1
script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$script_dir/../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

machine=$(ssh -- "$remote" uname -m)
case "$machine" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Архитектура VPS не поддерживается: $machine" >&2; exit 1 ;;
esac

(cd "$repo/backend" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$work/paddling" ./cmd/paddling)
# Отдельный каталог сборки исключает пересечение dist и node_modules при повторном деплое.
mkdir "$work/web"
tar -C "$repo/web" --exclude=node_modules --exclude=dist -cf - . | tar -C "$work/web" -xf -
(cd "$work/web" && npm ci && npm run build)
mv "$work/web/dist" "$work/static"
test -s "$work/static/index.html"
COPYFILE_DISABLE=1 tar -C "$work" -czf "$work/release.tar.gz" paddling static

release=$(ssh -- "$remote" 'set -eu
  cd /srv/paddling/releases
  release=$(mktemp -d release.XXXXXXXX)
  trap '\''rm -rf -- "$release"'\'' EXIT
  tar --no-same-owner -xzf - -C "$release"
  test -s "$release/paddling" && test -s "$release/static/index.html" || exit 1
  chmod -R u=rwX,go=rX "$release/static"
  chmod 0755 "$release" "$release/paddling"
  trap - EXIT
  printf "%s\n" "$release"' < "$work/release.tar.gz")

if [[ ! $release =~ ^release\.[[:alnum:]]+$ ]]; then
  echo "VPS не вернул имя загруженного релиза" >&2
  exit 1
fi

ssh -- "$remote" bash -s -- "$release" < "$script_dir/activate_release.sh"
