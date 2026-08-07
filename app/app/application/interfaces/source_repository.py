from __future__ import annotations

from abc import ABC, abstractmethod
from uuid import UUID

from app.domain.entities import Source
from app.domain.value_objects import Slug


class ISourceRepository(ABC):
    @abstractmethod
    async def add(self, source: Source) -> None: ...

    @abstractmethod
    async def update(self, source: Source) -> None: ...

    @abstractmethod
    async def get_by_id(self, source_id: UUID) -> Source | None: ...

    @abstractmethod
    async def get_by_slug(self, slug: Slug) -> Source | None: ...

    @abstractmethod
    async def list_active(self) -> list[Source]: ...
