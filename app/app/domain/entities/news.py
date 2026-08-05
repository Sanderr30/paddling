from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
from uuid import UUID, uuid4

from app.domain.entities.base import Entity
from app.domain.exceptions import EmptyValueError
from app.domain.value_objects import NewsCategory, Url


@dataclass(eq=False, kw_only=True)
class News(Entity):

    id: UUID = field(default_factory=uuid4)
    title: str
    url: Url
    source_id: UUID
    category: NewsCategory
    published_at: datetime
    summary: str = ""
    image_url: Url | None = None
    fetched_at: datetime = field(default_factory=lambda: datetime.now(timezone.utc))
    is_published: bool = False

    def __post_init__(self) -> None:
        if not self.title.strip():
            raise EmptyValueError("title")

    def publish(self) -> None:
        self.is_published = True

    def unpublish(self) -> None:
        self.is_published = False
