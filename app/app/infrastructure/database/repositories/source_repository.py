from __future__ import annotations

from uuid import UUID

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from app.application.interfaces import ISourceRepository
from app.domain.entities import Source
from app.domain.value_objects import Slug, Url
from app.infrastructure.database.models import SourceModel


class SqlAlchemySourceRepository(ISourceRepository):
    def __init__(self, session: AsyncSession) -> None:
        self._session = session

    async def add(self, source: Source) -> None:
        self._session.add(_to_model(source))

    async def update(self, source: Source) -> None:
        await self._session.merge(_to_model(source))

    async def get_by_id(self, source_id: UUID) -> Source | None:
        model = await self._session.get(SourceModel, source_id)
        return _to_entity(model) if model is not None else None

    async def get_by_slug(self, slug: Slug) -> Source | None:
        stmt = select(SourceModel).where(SourceModel.slug == str(slug))
        model = await self._session.scalar(stmt)
        return _to_entity(model) if model is not None else None

    async def list_active(self) -> list[Source]:
        stmt = select(SourceModel).where(SourceModel.is_active.is_(True))
        models = await self._session.scalars(stmt)
        return [_to_entity(model) for model in models]


def _to_model(source: Source) -> SourceModel:
    return SourceModel(
        id=source.id,
        name=source.name,
        slug=str(source.slug),
        base_url=str(source.base_url),
        is_active=source.is_active,
        created_at=source.created_at,
    )


def _to_entity(model: SourceModel) -> Source:
    return Source(
        id=model.id,
        name=model.name,
        slug=Slug(model.slug),
        base_url=Url(model.base_url),
        is_active=model.is_active,
        created_at=model.created_at,
    )
