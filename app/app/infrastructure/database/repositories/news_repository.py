from __future__ import annotations

from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from app.application.interfaces import INewsRepository
from app.domain.entities import News
from app.domain.value_objects import NewsCategory, Url
from app.infrastructure.database.models import NewsModel


class SqlAlchemyNewsRepository(INewsRepository):
    def __init__(self, session: AsyncSession) -> None:
        self._session = session

    async def add(self, news: News) -> None:
        self._session.add(_to_model(news))

    async def update(self, news: News) -> None:
        await self._session.merge(_to_model(news))

    async def get_by_id(self, news_id: UUID) -> News | None:
        model = await self._session.get(NewsModel, news_id)
        return _to_entity(model) if model is not None else None

    async def get_by_url(self, url: Url) -> News | None:
        stmt = select(NewsModel).where(NewsModel.url == str(url))
        model = await self._session.scalar(stmt)
        return _to_entity(model) if model is not None else None

    async def list_published(
        self,
        *,
        category: NewsCategory | None = None,
        limit: int = 20,
        offset: int = 0,
    ) -> list[News]:
        stmt = select(NewsModel).where(NewsModel.is_published.is_(True))
        if category is not None:
            stmt = stmt.where(NewsModel.category == category)
        stmt = stmt.order_by(NewsModel.published_at.desc()).limit(limit).offset(offset)

        models = await self._session.scalars(stmt)
        return [_to_entity(model) for model in models]


def _to_model(news: News) -> NewsModel:
    return NewsModel(
        id=news.id,
        title=news.title,
        url=str(news.url),
        source_id=news.source_id,
        category=news.category,
        published_at=news.published_at,
        summary=news.summary,
        image_url=str(news.image_url) if news.image_url is not None else None,
        fetched_at=news.fetched_at,
        is_published=news.is_published,
    )


def _to_entity(model: NewsModel) -> News:
    return News(
        id=model.id,
        title=model.title,
        url=Url(model.url),
        source_id=model.source_id,
        category=model.category,
        published_at=model.published_at,
        summary=model.summary,
        image_url=Url(model.image_url) if model.image_url is not None else None,
        fetched_at=model.fetched_at,
        is_published=model.is_published,
    )
