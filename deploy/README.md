# deploy — инфраструктура VPS

Конфиги для деплоя на Ubuntu-VPS. Ничего отсюда не запускается локально —
это то, что копируется/линкуется на сервере.

| Файл | Назначение |
|---|---|
| [nginx/paddling.conf](nginx/paddling.conf) | Реверс-прокси на uvicorn (`app/`) + прямая раздача `/static/` силами Nginx (без похода в Python-процесс). |
| [systemd/paddling-app.service](systemd/paddling-app.service) | Юнит для backend'а (`app/`) — постоянный процесс, `uvicorn app.main:app`. |
| [systemd/paddling-bot.service](systemd/paddling-bot.service) | Юнит для Telegram-бота (`bot/`) — постоянный процесс (polling). |
| [systemd/paddling-parser.service](systemd/paddling-parser.service) | Юнит для парсера (`parser/`) — `Type=oneshot`, запускается по расписанию (таймер/cron), не крутится постоянно. |
| [scripts/backup_db.sh](scripts/backup_db.sh) | `pg_dump` + gzip + удаление бэкапов старше `BACKUP_RETENTION_DAYS` дней. Предназначен для запуска по cron. |
| [scripts/restore_db.sh](scripts/restore_db.sh) | Восстановление БД из бэкапа, созданного `backup_db.sh`. |

Общее описание архитектуры — в [../docs/architecture.md](../docs/architecture.md).
