from __future__ import annotations

from pathlib import Path

from fastapi import FastAPI
from fastapi.staticfiles import StaticFiles

from app.presentation.api.v1 import api_router
from app.presentation.web import news_router

app = FastAPI(title="Paddling")

app.include_router(api_router)
app.include_router(news_router)

_STATIC_DIR = Path(__file__).resolve().parent / "presentation" / "web" / "static"
app.mount("/static", StaticFiles(directory=str(_STATIC_DIR)), name="static")


@app.get("/health")
async def health() -> dict[str, str]:
    return {"status": "ok"}
