# bot — Telegram-бот

Пакет `paddling-bot` (Aiogram 3.x). Зависит от `paddling-app` как
workspace-зависимость (см. [pyproject.toml](pyproject.toml)) и переиспользует
его `domain`/`application` слои — не дублирует сущности и use case'ы, а
вызывает их напрямую (`app.application.use_cases...`).

| Файл / папка | Назначение |
|---|---|
| [bot/main.py](bot/main.py) | Точка входа — здесь появится создание `Bot`/`Dispatcher` из aiogram, регистрация роутеров/хендлеров и запуск polling (или webhook). |
| `bot/handlers/` | Обработчики команд и сообщений (например, `/start`, `/latest`, подписка на рассылку). |
| `bot/keyboards/` | Inline- и reply-клавиатуры. |
| `bot/middlewares/` | Middleware aiogram — например, DI-инъекция use case'ов из `paddling-app` в хендлеры. |
| `bot/infrastructure/` | Если боту понадобится своя реализация какого-то порта из `app.application.interfaces` — например, `TelegramNotifier(INotifier)`. |
| `tests/` | Тесты бота. |

Общее описание архитектуры — в [../docs/architecture.md](../docs/architecture.md).
