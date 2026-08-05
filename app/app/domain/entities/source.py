from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
from uuid import UUID, uuid4

from app.domain.entities.base import Entity
from app.domain.exceptions import EmptyValueError
from app.domain.value_objects import Slug, Url


@dataclass(eq=False, kw_only=True)
class Source(Entity):

    id: UUID = field(default_factory=uuid4)
    name: str
    slug: Slug
    base_url: Url
    is_active: bool = True
    created_at: datetime = field(default_factory=lambda: datetime.now(timezone.utc))

    def __post_init__(self) -> None:
        if not self.name.strip():
            raise EmptyValueError("name")

    def activate(self) -> None:
        self.is_active = True

    def deactivate(self) -> None:
        self.is_active = False
