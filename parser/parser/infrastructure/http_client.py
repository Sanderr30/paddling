from __future__ import annotations

import httpx

from parser.config import get_settings


def build_http_client() -> httpx.AsyncClient:
    settings = get_settings()
    return httpx.AsyncClient(
        timeout=settings.parser_request_timeout,
        headers={"User-Agent": settings.parser_user_agent},
        follow_redirects=True,
    )
