from __future__ import annotations

from functools import lru_cache
from pathlib import Path

from pydantic_settings import BaseSettings, SettingsConfigDict

# parser/parser/config.py -> parser/parser -> parser -> корень репозитория
_REPO_ROOT = Path(__file__).resolve().parents[2]


class ParserSettings(BaseSettings):
    model_config = SettingsConfigDict(env_file=_REPO_ROOT / ".env", extra="ignore")

    # Java-бэкенд (app/, Spring Boot). Парсер больше не ходит в Postgres
    # напрямую — только через HTTP API (GET /api/sources, POST /api/news).
    backend_base_url: str = "http://localhost:8081"
    # Общий секрет для POST /api/news (см. app/.../security/ApiKeyAuthFilter).
    # "change-me" совпадает с дефолтом app.security.api-key в application.yml
    # — для локальной разработки достаточно без дополнительной настройки.
    backend_api_key: str = "change-me"
    parser_request_timeout: float = 15.0
    parser_user_agent: str = "PaddlingBot/1.0"


@lru_cache
def get_settings() -> ParserSettings:
    return ParserSettings()
