from __future__ import annotations

from functools import lru_cache
from pathlib import Path

from pydantic_settings import BaseSettings, SettingsConfigDict

# parser/parser/config.py -> parser/parser -> parser -> корень репозитория
_REPO_ROOT = Path(__file__).resolve().parents[2]


class ParserSettings(BaseSettings):
    model_config = SettingsConfigDict(env_file=_REPO_ROOT / ".env", extra="ignore")

    # Адрес HTTP API, из которого парсер получает список источников.
    backend_base_url: str = "http://localhost:8081"
    # Значение должно совпадать с API_KEY сервера для POST /api/news.
    backend_api_key: str = "change-me"
    parser_request_timeout: float = 15.0
    parser_user_agent: str = "PaddlingBot/1.0"


@lru_cache
def get_settings() -> ParserSettings:
    return ParserSettings()
