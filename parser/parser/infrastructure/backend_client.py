from __future__ import annotations

from dataclasses import dataclass
from uuid import UUID

import httpx

from parser.config import get_settings
from parser.models import RawNewsItem


@dataclass(frozen=True, slots=True)
class BackendSource:
    """Источник, как его отдаёт GET /api/sources — только то, что нужно
    парсеру: id (чтобы подставить в POST /api/news) и slug (чтобы
    выбрать нужную реализацию в _SOURCES_BY_SLUG)."""

    id: UUID
    name: str
    slug: str
    base_url: str


def _client() -> httpx.AsyncClient:
    settings = get_settings()
    return httpx.AsyncClient(
        base_url=settings.backend_base_url,
        timeout=settings.parser_request_timeout,
        # X-Api-Key нужен только для POST /api/news (см. ApiKeyAuthFilter на
        # Java-стороне) — но GET /api/sources публичный и лишний заголовок
        # там просто игнорируется, так что проще слать его всегда одним
        # общим клиентом, чем заводить два варианта.
        headers={"User-Agent": settings.parser_user_agent, "X-Api-Key": settings.backend_api_key},
    )


async def list_active_sources() -> list[BackendSource]:
    async with _client() as client:
        response = await client.get("/api/sources")
        response.raise_for_status()
        return [
            BackendSource(
                id=UUID(item["id"]),
                name=item["name"],
                slug=item["slug"],
                base_url=item["baseUrl"],
            )
            for item in response.json()
        ]


async def ingest_news(item: RawNewsItem, source_id: UUID) -> None:
    """POST /api/news — бэкенд сам делает дедуп по url (см.
    NewsService.saveParsedNews на Java-стороне), так что повторные вызовы
    для уже виденной новости безопасны и идемпотентны по факту."""
    payload = {
        "title": item.title,
        "url": item.url,
        "category": item.category.value,
        "publishedAt": item.published_at.isoformat(),
        "summary": item.summary,
        "imageUrl": item.image_url,
        "sourceId": str(source_id),
    }
    async with _client() as client:
        response = await client.post("/api/news", json=payload)
        response.raise_for_status()
