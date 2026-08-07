from __future__ import annotations

from uuid import UUID

from app.application.dto import RawNewsItem
from app.application.interfaces import INewsRepository
from app.domain.entities import News


class SaveParsedNewsUseCase:
    def __init__(self, news_repository: INewsRepository) -> None:
        self._news_repository = news_repository

    async def execute(self, *, raw_item: RawNewsItem, source_id: UUID) -> News:
        existing = await self._news_repository.get_by_url(raw_item.url)
        if existing is not None:
            return existing

        news = News(
            title=raw_item.title,
            url=raw_item.url,
            source_id=source_id,
            category=raw_item.category,
            published_at=raw_item.published_at,
            summary=raw_item.summary,
            image_url=raw_item.image_url,
        )
        # MVP: без модерации — всё, что нашёл парсер, сразу видно на сайте/в API.
        # PublishNewsUseCase/UnpublishNewsUseCase остаются для ручного скрытия
        # отдельных новостей позже.
        news.publish()
        await self._news_repository.add(news)
        return news
