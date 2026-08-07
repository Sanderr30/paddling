from __future__ import annotations

from abc import ABC, abstractmethod
from uuid import UUID

from app.domain.entities import News
from app.domain.value_objects import NewsCategory, Url


class INewsRepository(ABC):
    @abstractmethod
    async def add(self, news: News) -> None: ...

    @abstractmethod
    async def update(self, news: News) -> None: ...

    @abstractmethod
    async def get_by_id(self, news_id: UUID) -> News | None: ...

    @abstractmethod
    async def get_by_url(self, url: Url) -> News | None: ...

    @abstractmethod
    async def list_published(
        self,
        *,
        category: NewsCategory | None = None,
        limit: int = 20,
        offset: int = 0,
    ) -> list[News]: ...
