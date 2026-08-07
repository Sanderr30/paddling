from __future__ import annotations

from uuid import UUID

from app.application.interfaces import INewsRepository
from app.domain.entities import News
from app.domain.exceptions import NewsNotFoundError


class PublishNewsUseCase:
    def __init__(self, news_repository: INewsRepository) -> None:
        self._news_repository = news_repository

    async def execute(self, *, news_id: UUID) -> News:
        news = await self._news_repository.get_by_id(news_id)
        if news is None:
            raise NewsNotFoundError(news_id)

        news.publish()
        await self._news_repository.update(news)
        return news


class UnpublishNewsUseCase:
    def __init__(self, news_repository: INewsRepository) -> None:
        self._news_repository = news_repository

    async def execute(self, *, news_id: UUID) -> News:
        news = await self._news_repository.get_by_id(news_id)
        if news is None:
            raise NewsNotFoundError(news_id)

        news.unpublish()
        await self._news_repository.update(news)
        return news
