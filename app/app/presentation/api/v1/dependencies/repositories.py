from __future__ import annotations

from fastapi import Depends
from sqlalchemy.ext.asyncio import AsyncSession

from app.application.interfaces import INewsRepository
from app.infrastructure.database.repositories import SqlAlchemyNewsRepository
from app.presentation.api.v1.dependencies.db import get_db_session


def get_news_repository(
    session: AsyncSession = Depends(get_db_session),
) -> INewsRepository:
    return SqlAlchemyNewsRepository(session)
