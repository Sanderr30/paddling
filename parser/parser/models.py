from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from enum import Enum


class NewsCategory(str, Enum):
    """Совпадает по именам с Java `NewsCategory` (Enum.name()) — это то,
    что реально уходит в JSON при POST /api/news (см.
    NewsIngestRequest на Java-стороне)."""

    COMPETITIONS = "COMPETITIONS"
    GEAR = "GEAR"
    WATER_LEVELS = "WATER_LEVELS"
    ROUTES = "ROUTES"
    GENERAL = "GENERAL"


@dataclass(frozen=True, slots=True)
class RawNewsItem:
    """То, что парсер извлёк со страницы источника, ещё без sourceId —
    его парсер знает только после GET /api/sources. Раньше это был
    объект в app/ (Python), теперь — только DTO для похода по HTTP."""

    title: str
    url: str
    category: NewsCategory
    published_at: datetime
    summary: str
    image_url: str | None
