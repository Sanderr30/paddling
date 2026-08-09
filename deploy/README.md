# deploy — инфраструктура VPS

Конфиги для деплоя на Ubuntu-VPS. Ничего отсюда не запускается локально —
это то, что копируется/линкуется на сервере.

✅ **Прогнано на реальном VPS (2026-08-09)** — Ubuntu 24.04 LTS, 2 vCPU/
2 ГБ RAM, не только синтаксически проверено. Подтверждено вживую по
каждому шагу: пакеты ставятся как описано (шаг 1), `paddling-app.service`
реально стартует (`java -jar`, Liquibase накатывает схему с нуля на
чистой БД за секунды, Tomcat поднимается, `GET /api/news` отвечает),
Nginx-реверс-прокси работает (проверено `curl -H "Host: ..."`), `ufw`
корректно ограничивает доступ снаружи только до SSH/80/443.

⚠️ Не всё ещё закрыто: HTTPS (шаг 6, `certbot`) на момент этой правки
не пройден — упёрлись в задержку с .ru-доменом (см. врезку в шаге 6),
не в сами конфиги. `parser/` (шаг 8) ещё не развёрнут. Обновлю этот
абзац, когда оба будут готовы.

| Файл | Назначение |
|---|---|
| [nginx/paddling.conf](nginx/paddling.conf) | Реверс-прокси: весь трафик на `app/` (`127.0.0.1:8081`). Статику отдельно не раздаёт — она внутри jar (`BOOT-INF/classes/static/`), Spring Boot отдаёт сам. |
| [systemd/paddling-app.service](systemd/paddling-app.service) | Юнит для backend'а (`app/`) — постоянный процесс, `java -jar app.jar`. |
| [systemd/paddling-bot.service](systemd/paddling-bot.service) | Юнит для Telegram-бота (`bot/`) — постоянный процесс (polling). **`bot/` ещё не реализован** — юнит написан заранее, не включать до готовности. |
| [systemd/paddling-parser.service](systemd/paddling-parser.service) | Юнит для парсера (`parser/`) — `Type=oneshot`, сам по себе не запускается по расписанию (нет `[Install]`), его включает `paddling-parser.timer` ниже. |
| [systemd/paddling-parser.timer](systemd/paddling-parser.timer) | Таймер — запускает `paddling-parser.service` каждые 3 часа (`OnCalendar=*-*-* 0/3:00:00`), + `RandomizedDelaySec=600` (не бить точно по границе часа, вежливее к сайтам-источникам), + `Persistent=true` (если VPS был выключен в момент запуска — прогонит сразу при следующей загрузке, не пропустит). |
| [scripts/backup_db.sh](scripts/backup_db.sh) | `pg_dump` + gzip + удаление бэкапов старше `BACKUP_RETENTION_DAYS` дней. Предназначен для запуска по cron. |
| [scripts/restore_db.sh](scripts/restore_db.sh) | Восстановление БД из бэкапа, созданного `backup_db.sh`. |
| [scripts/deploy_app.sh](scripts/deploy_app.sh) | Собирает jar **локально** и заливает на VPS + перезапускает `paddling-app` — обычный путь обновления `app/` (см. "Обновление `app/`" ниже). |

## Настройка VPS с нуля

Порядок для новой Ubuntu-машины. Заменить `paddling.example.com` и
`user@vps-host` везде на реальные значения.

**1. Базовые пакеты (от root, разово):**

```bash
apt update && apt upgrade -y
apt install -y openjdk-21-jre-headless postgresql postgresql-contrib nginx \
  certbot python3-certbot-nginx ufw
```

Только `jre` (не `jdk`) — собирать `app/` на сервере не планируется
(см. "Обновление `app/`" ниже), для запуска готового jar нужен только
рантайм.

**2. Пользователь и структура каталогов:**

```bash
adduser --system --group --home /srv/paddling paddling
mkdir -p /srv/paddling/{app/build/libs,bot,parser}
chown -R paddling:paddling /srv/paddling
```

**3. PostgreSQL** — создать БД и пользователя (значения должны совпадать
с `POSTGRES_*` в `/srv/paddling/.env`, см. следующий шаг):

```bash
sudo -u postgres psql -c "CREATE USER paddling WITH PASSWORD 'реальный-пароль';"
sudo -u postgres psql -c "CREATE DATABASE paddling OWNER paddling;"
```

Схему создаёт сам `app/` через Liquibase при первом старте — руками
ничего накатывать не нужно (см. `app/README.md`, "Liquibase-миграции").

**4. `.env`** — скопировать [`.env.example`](../.env.example) из корня
репозитория в `/srv/paddling/.env`, заполнить реальными значениями (не
`change-me`): `POSTGRES_PASSWORD` (тот же, что на шаге 3), `API_KEY`,
`ADMIN_PASSWORD`, `JWT_SECRET` (сгенерировать случайные — например
`openssl rand -hex 32`), `SERVER_ADDRESS=127.0.0.1` (см. комментарий в
файле — иначе `app/` слушает все интерфейсы в обход Nginx/HTTPS).

```bash
chmod 600 /srv/paddling/.env
chown paddling:paddling /srv/paddling/.env
```

**5. Первый деплой `app/`** — собрать jar локально и залить (см.
[`scripts/deploy_app.sh`](scripts/deploy_app.sh) и раздел
"Обновление `app/`" ниже), затем:

```bash
cp deploy/systemd/paddling-app.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now paddling-app
systemctl status paddling-app
journalctl -u paddling-app -f   # смотреть, что реально стартовало
```

Проверить: `curl http://127.0.0.1:8081/api/news` с самого VPS должен
вернуть `[]` или реальные новости (не ошибку соединения).

**6. Nginx + HTTPS:**

```bash
cp deploy/nginx/paddling.conf /etc/nginx/sites-available/paddling.conf
# поправить server_name внутри на реальный домен, если ещё не поправлено
ln -s /etc/nginx/sites-available/paddling.conf /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx

# домен уже должен указывать на IP этого VPS (A-запись) — certbot
# проверяет это при выпуске сертификата:
certbot --nginx -d paddling.example.com
```

`certbot` сам дописывает в конфиг блок на 443 и редирект с 80 — руками
не трогать. Проверить автопродление: `certbot renew --dry-run`.

⚠️ **Реальная находка про домены `.ru`/`.рф`/`.su` (2026-08-09):** сразу
после покупки такого домена он может не резолвиться вообще — у
регистратора (проверено на reg.ru) есть отдельный шаг «идентификация
администратора домена через Госуслуги», без которого DNS не заработает.
Без него официально обещают до 3 рабочих дней ожидания (по факту в
нашем случае прошло заметно быстрее). Диагностика:

```bash
# Статус у самого регистратора/реестра — ищем UNVERIFIED
whois rafting-news.ru | grep state

# DNS напрямую через HTTPS (в обход возможных проблем с UDP/53 или ICMP
# у себя в сети — см. ниже) — Cloudflare и Google дают независимые кэши,
# если один показывает NXDOMAIN, стоит попробовать оба:
curl -s "https://cloudflare-dns.com/dns-query?name=ВАШ-ДОМЕН&type=A" -H "accept: application/dns-json"
curl -s "https://dns.google/resolve?name=ВАШ-ДОМЕН&type=A"
```

Если `dig`/`ping` у себя локально вообще не отвечают (не «домена нет», а
именно тайм-аут) — скорее всего, дело не в домене, а в VPN/роутере,
блокирующем ICMP и/или порт 53; `curl` к DNS-over-HTTPS выше это обходит,
раз обычный HTTPS-трафик у вас работает.

Ещё один нюанс: WHOIS-статус (`whois.tcinet.ru` для `.ru`) может стать
`VERIFIED` раньше, чем реальные авторитетные серверы зоны `.ru` начнут
отдавать ответ — это разные системы у реестра с независимым временем
публикации. Поле `"Comment"` в ответе `dns.google` показывает, какой
именно сервер ответил — если это авторитетный сервер зоны (например
`*.tld-servers.ru`/`*.dns.ripn.net`), а не чей-то кэш, то NXDOMAIN
оттуда — это не устаревший кэш, а факт "ещё не опубликовано", и
остаётся только ждать.

**7. Firewall (ufw)** — снаружи должны быть видны только SSH/80/443,
Postgres (5432) и голый `app/` (8081) — нет:

```bash
ufw allow OpenSSH
ufw allow 80,443/tcp
ufw enable
ufw status
```

Если на шаге 4 `SERVER_ADDRESS=127.0.0.1` выставлен верно — 8081 и так
недоступен снаружи (Tomcat физически не слушает внешний интерфейс), это
второй, независимый уровень защиты того же самого.

**8. `parser/`** — исходники Python, собирать не нужно, но нужен `uv`:

```bash
curl -LsSf https://astral.sh/uv/install.sh | sh   # от пользователя paddling
git clone <repo-url> /srv/paddling/repo            # или rsync без .git
ln -s /srv/paddling/repo/parser /srv/paddling/parser
cd /srv/paddling/parser && uv sync
```

Дальше — включить таймер, см. "Включение таймера" ниже. `bot/` —
аналогично, когда будет реализован (юнит уже готов, см. таблицу выше).

**9. Бэкапы** — `crontab -e` от пользователя `paddling`:

```
0 3 * * * /srv/paddling/repo/deploy/scripts/backup_db.sh >> /var/log/paddling/backup.log 2>&1
```

## Обновление `app/`

Jar собирается **локально** (или в будущем — в CI), не на VPS — сервер
получает только готовый файл. Так проще: на сервере нужен только JRE, не
Gradle/JDK, и не тратится память слабого VPS на сборку.

```bash
./deploy/scripts/deploy_app.sh user@vps-host
```

Скрипт сам: собирает `app/build/libs/app.jar` офлайн, заливает на сервер
поверх старого, перезапускает `paddling-app`. Смотреть логи после —
`ssh user@vps-host journalctl -u paddling-app -n 50 --no-pager`.

## Включение таймера парсера на VPS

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
