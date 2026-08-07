from __future__ import annotations

from app.application.interfaces import INewsRepository
from app.domain.entities import News
from app.domain.value_objects import NewsCategory


class ListPublishedNewsUseCase:
    def __init__(self, news_repository: INewsRepository) -> None:
        self._news_repository = news_repository

    async def execute(
        self,
        *,
        category: NewsCategory | None = None,
        limit: int = 20,
        offset: int = 0,
    ) -> list[News]:
        return await self._news_repository.list_published(
            category=category, limit=limit, offset=offset
        )
