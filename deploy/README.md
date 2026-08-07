# deploy — инфраструктура VPS

Конфиги для деплоя на Ubuntu-VPS. Ничего отсюда не запускается локально —
это то, что копируется/линкуется на сервере.

| Файл | Назначение |
|---|---|
| [nginx/paddling.conf](nginx/paddling.conf) | Реверс-прокси на uvicorn (`app/`) + прямая раздача `/static/` силами Nginx (без похода в Python-процесс). |
| [systemd/paddling-app.service](systemd/paddling-app.service) | Юнит для backend'а (`app/`) — постоянный процесс, `uvicorn app.main:app`. |
| [systemd/paddling-bot.service](systemd/paddling-bot.service) | Юнит для Telegram-бота (`bot/`) — постоянный процесс (polling). |
| [systemd/paddling-parser.service](systemd/paddling-parser.service) | Юнит для парсера (`parser/`) — `Type=oneshot`, сам по себе не запускается по расписанию (нет `[Install]`), его включает `paddling-parser.timer` ниже. |
| [systemd/paddling-parser.timer](systemd/paddling-parser.timer) | Таймер — запускает `paddling-parser.service` каждые 3 часа (`OnCalendar=*-*-* 0/3:00:00`), + `RandomizedDelaySec=600` (не бить точно по границе часа, вежливее к сайтам-источникам), + `Persistent=true` (если VPS был выключен в момент запуска — прогонит сразу при следующей загрузке, не пропустит). |
| [scripts/backup_db.sh](scripts/backup_db.sh) | `pg_dump` + gzip + удаление бэкапов старше `BACKUP_RETENTION_DAYS` дней. Предназначен для запуска по cron. |
| [scripts/restore_db.sh](scripts/restore_db.sh) | Восстановление БД из бэкапа, созданного `backup_db.sh`. |

## Включение таймера на VPS

```bash
sudo cp deploy/systemd/paddling-parser.service deploy/systemd/paddling-parser.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now paddling-parser.timer   # включаем ИМЕННО таймер, не .service напрямую

# Проверить, когда следующий запуск и когда был последний:
systemctl list-timers paddling-parser.timer

# Прогнать вручную прямо сейчас, не дожидаясь расписания:
sudo systemctl start paddling-parser.service

# Посмотреть логи последнего запуска:
journalctl -u paddling-parser.service -n 50 --no-pager
```

Общее описание архитектуры — в [../docs/architecture.md](../docs/architecture.md).
