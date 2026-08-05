from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime

from app.domain.value_objects import NewsCategory, Url


@dataclass(frozen=True, kw_only=True, slots=True)
class RawNewsItem:
    title: str
    url: Url
    category: NewsCategory
    published_at: datetime
    summary: str = ""
    image_url: Url | None = None
