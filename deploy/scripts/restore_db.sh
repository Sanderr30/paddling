#!/usr/bin/env bash
# Восстановление БД из бэкапа, созданного backup_db.sh.
# Использование: ./restore_db.sh /var/backups/paddling/paddling_2026-01-01_03-00-00.sql.gz

set -euo pipefail

: "${POSTGRES_DB:?POSTGRES_DB не задан}"
: "${POSTGRES_USER:?POSTGRES_USER не задан}"
: "${POSTGRES_HOST:=localhost}"
: "${POSTGRES_PORT:=5432}"

dump_file="${1:?Укажите путь к файлу бэкапа (*.sql.gz)}"

echo "Восстановление $POSTGRES_DB из $dump_file ..."
gunzip -c "$dump_file" | PGPASSWORD="${POSTGRES_PASSWORD:-}" psql \
  --host="$POSTGRES_HOST" \
  --port="$POSTGRES_PORT" \
  --username="$POSTGRES_USER" \
  --dbname="$POSTGRES_DB"

echo "Готово"
