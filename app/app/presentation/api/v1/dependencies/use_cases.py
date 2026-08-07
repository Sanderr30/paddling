from __future__ import annotations

from fastapi import Depends

from app.application.interfaces import INewsRepository
from app.application.use_cases import (
    ListPublishedNewsUseCase,
    PublishNewsUseCase,
    UnpublishNewsUseCase,
)
from app.presentation.api.v1.dependencies.repositories import get_news_repository


def get_list_published_news_use_case(
    news_repository: INewsRepository = Depends(get_news_repository),
) -> ListPublishedNewsUseCase:
    return ListPublishedNewsUseCase(news_repository)


def get_publish_news_use_case(
    news_repository: INewsRepository = Depends(get_news_repository),
) -> PublishNewsUseCase:
    return PublishNewsUseCase(news_repository)


def get_unpublish_news_use_case(
    news_repository: INewsRepository = Depends(get_news_repository),
) -> UnpublishNewsUseCase:
    return UnpublishNewsUseCase(news_repository)
