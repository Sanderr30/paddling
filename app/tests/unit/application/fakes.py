from __future__ import annotations

from uuid import UUID

from app.application.interfaces import INewsRepository
from app.domain.entities import News
from app.domain.value_objects import NewsCategory, Url


class FakeNewsRepository(INewsRepository):
    def __init__(self) -> None:
        self._by_id: dict[UUID, News] = {}

    async def add(self, news: News) -> None:
        self._by_id[news.id] = news

    async def update(self, news: News) -> None:
        self._by_id[news.id] = news

    async def get_by_id(self, news_id: UUID) -> News | None:
        return self._by_id.get(news_id)

    async def get_by_url(self, url: Url) -> News | None:
        for news in self._by_id.values():
            if news.url == url:
                return news
        return None

    async def list_published(
        self,
        *,
        category: NewsCategory | None = None,
        limit: int = 20,
        offset: int = 0,
    ) -> list[News]:
        items = [n for n in self._by_id.values() if n.is_published]
        if category is not None:
            items = [n for n in items if n.category == category]
        items.sort(key=lambda n: n.published_at, reverse=True)
        return items[offset : offset + limit]
