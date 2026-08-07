from __future__ import annotations

from uuid import UUID

from fastapi import APIRouter, Depends, HTTPException, Query, status

from app.application.use_cases import (
    ListPublishedNewsUseCase,
    PublishNewsUseCase,
    UnpublishNewsUseCase,
)
from app.domain.exceptions import NewsNotFoundError
from app.domain.value_objects import NewsCategory
from app.presentation.api.v1.dependencies import (
    get_list_published_news_use_case,
    get_publish_news_use_case,
    get_unpublish_news_use_case,
)
from app.presentation.api.v1.schemas import NewsRead

router = APIRouter(prefix="/news", tags=["news"])


@router.get("", response_model=list[NewsRead])
async def list_news(
    category: NewsCategory | None = None,
    limit: int = Query(default=20, ge=1, le=100),
    offset: int = Query(default=0, ge=0),
    use_case: ListPublishedNewsUseCase = Depends(get_list_published_news_use_case),
) -> list[NewsRead]:
    news_list = await use_case.execute(category=category, limit=limit, offset=offset)
    return [NewsRead.from_entity(news) for news in news_list]


@router.post("/{news_id}/publish", response_model=NewsRead)
async def publish_news(
    news_id: UUID,
    use_case: PublishNewsUseCase = Depends(get_publish_news_use_case),
) -> NewsRead:
    try:
        news = await use_case.execute(news_id=news_id)
    except NewsNotFoundError as exc:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(exc)) from exc
    return NewsRead.from_entity(news)


@router.post("/{news_id}/unpublish", response_model=NewsRead)
async def unpublish_news(
    news_id: UUID,
    use_case: UnpublishNewsUseCase = Depends(get_unpublish_news_use_case),
) -> NewsRead:
    try:
        news = await use_case.execute(news_id=news_id)
    except NewsNotFoundError as exc:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(exc)) from exc
    return NewsRead.from_entity(news)
