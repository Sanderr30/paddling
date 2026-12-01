# Telegram-бот Paddling

Пакет `paddling-bot` содержит каркас Telegram-бота на Aiogram 3.x. В точке входа пока нет запуска polling, регистрации обработчиков или запросов к API. Для будущих команд чтения ленты доступен публичный маршрут Go-сервера `GET /api/news`.

| Каталог | Назначение |
|---|---|
| [bot/main.py](bot/main.py) | Точка входа для запуска бота. |
| `bot/handlers/` | Обработчики команд и сообщений. |
| `bot/keyboards/` | Клавиатуры Telegram. |
| `bot/middlewares/` | Middleware Aiogram. |
| `bot/infrastructure/` | Клиенты внешних сервисов. |
| `tests/` | Тесты бота. |

[Архитектура Paddling](../docs/architecture.md)
