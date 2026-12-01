from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from enum import Enum


class NewsCategory(str, Enum):
    """Категории в JSON для POST /api/news."""

    COMPETITIONS = "COMPETITIONS"
    GEAR = "GEAR"
    WATER_LEVELS = "WATER_LEVELS"
    ROUTES = "ROUTES"
    GENERAL = "GENERAL"


@dataclass(frozen=True, slots=True)
class RawNewsItem:
    """Материал со страницы источника. Клиент добавляет sourceId при отправке."""

    title: str
    url: str
    category: NewsCategory
    published_at: datetime
    summary: str
    image_url: str | None
