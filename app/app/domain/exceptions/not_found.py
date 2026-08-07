from __future__ import annotations

from uuid import UUID

from app.domain.exceptions.base import DomainError


class NewsNotFoundError(DomainError):
    def __init__(self, news_id: UUID) -> None:
        super().__init__(f"Новость {news_id} не найдена")
        self.news_id = news_id
