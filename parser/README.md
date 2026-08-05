# parser — парсеры новостей

Пакет `paddling-parser` (BeautifulSoup4 + HTTPX). Зависит от `paddling-app`
как workspace-зависимость (см. [pyproject.toml](pyproject.toml)) и вызывает
его use case'ы (например, «сохранить спарсенную новость») вместо прямой
работы с БД.

| Файл / папка | Назначение |
|---|---|
| [parser/main.py](parser/main.py) | Точка входа — запуск сбора новостей по всем источникам из `sources/`. Вызывается по расписанию (cron / systemd-timer на VPS, см. [../deploy/](../deploy/README.md)). |
| `parser/sources/` | По одному модулю на каждый сайт-источник. Каждый реализует порт `INewsSource` из `app.application.interfaces`, отдавая единый формат данных дальше в use case. |
| `parser/infrastructure/` | Общая обвязка вокруг HTTPX/BeautifulSoup4 — HTTP-клиент с таймаутами/User-Agent, хелперы парсинга HTML, — используется всеми `sources/`. |
| `tests/` | Тесты парсеров. |

Общее описание архитектуры — в [../docs/architecture.md](../docs/architecture.md).
