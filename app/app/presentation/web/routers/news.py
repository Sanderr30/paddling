from __future__ import annotations

from pathlib import Path

from fastapi import APIRouter, Depends, Request
from fastapi.templating import Jinja2Templates

from app.application.use_cases import ListPublishedNewsUseCase
from app.domain.value_objects import NewsCategory
from app.presentation.api.v1.dependencies import get_list_published_news_use_case

router = APIRouter()

_TEMPLATES_DIR = Path(__file__).resolve().parent.parent / "templates"
templates = Jinja2Templates(directory=str(_TEMPLATES_DIR))

CATEGORY_LABELS: dict[NewsCategory, str] = {
    NewsCategory.COMPETITIONS: "Соревнования",
    NewsCategory.GEAR: "Снаряжение",
    NewsCategory.WATER_LEVELS: "Уровень воды",
    NewsCategory.ROUTES: "Маршруты",
    NewsCategory.GENERAL: "Общее",
}


@router.get("/")
async def news_list(
    request: Request,
    category: NewsCategory | None = None,
    use_case: ListPublishedNewsUseCase = Depends(get_list_published_news_use_case),
):
    items = await use_case.execute(category=category, limit=50)
    return templates.TemplateResponse(
        request=request,
        name="news_list.html",
        context={
            "news_list": items,
            "selected_category": category.value if category is not None else None,
            "categories": list(NewsCategory),
            "category_labels": CATEGORY_LABELS,
        },
    )
