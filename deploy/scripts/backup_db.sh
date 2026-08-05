#!/usr/bin/env bash
# Бэкап PostgreSQL через pg_dump. Предполагается запуск по cron, например:
#   0 3 * * * /srv/paddling/deploy/scripts/backup_db.sh >> /var/log/paddling/backup.log 2>&1
#
# Переменные окружения (POSTGRES_*, BACKUP_DIR, BACKUP_RETENTION_DAYS)
# берутся из /srv/paddling/.env — см. .env.example.

set -euo pipefail

: "${BACKUP_DIR:=/var/backups/paddling}"
: "${BACKUP_RETENTION_DAYS:=14}"
: "${POSTGRES_DB:?POSTGRES_DB не задан}"
: "${POSTGRES_USER:?POSTGRES_USER не задан}"
: "${POSTGRES_HOST:=localhost}"
: "${POSTGRES_PORT:=5432}"

timestamp="$(date +%Y-%m-%d_%H-%M-%S)"
mkdir -p "$BACKUP_DIR"

dump_file="${BACKUP_DIR}/paddling_${timestamp}.sql.gz"

PGPASSWORD="${POSTGRES_PASSWORD:-}" pg_dump \
  --host="$POSTGRES_HOST" \
  --port="$POSTGRES_PORT" \
  --username="$POSTGRES_USER" \
  --dbname="$POSTGRES_DB" \
  --no-owner --no-privileges \
  | gzip > "$dump_file"

echo "Бэкап создан: $dump_file"

# Удаляем бэкапы старше BACKUP_RETENTION_DAYS дней
find "$BACKUP_DIR" -name "paddling_*.sql.gz" -mtime "+${BACKUP_RETENTION_DAYS}" -delete

echo "Старые бэкапы (>${BACKUP_RETENTION_DAYS}д) удалены"
