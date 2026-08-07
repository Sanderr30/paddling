from __future__ import annotations

from datetime import datetime
from uuid import UUID

from pydantic import BaseModel

from app.domain.entities import News
from app.domain.value_objects import NewsCategory


class NewsRead(BaseModel):
    id: UUID
    title: str
    url: str
    category: NewsCategory
    published_at: datetime
    summary: str
    image_url: str | None
    is_published: bool

    @classmethod
    def from_entity(cls, news: News) -> NewsRead:
        return cls(
            id=news.id,
            title=news.title,
            url=str(news.url),
            category=news.category,
            published_at=news.published_at,
            summary=news.summary,
            image_url=str(news.image_url) if news.image_url is not None else None,
            is_published=news.is_published,
        )
