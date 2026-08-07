from __future__ import annotations

from fastapi import APIRouter

from app.presentation.api.v1.routers import news_router

api_router = APIRouter(prefix="/api/v1")
api_router.include_router(news_router)
