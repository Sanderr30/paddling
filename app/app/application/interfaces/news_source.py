from __future__ import annotations

from abc import ABC, abstractmethod

from app.application.dto import RawNewsItem


class INewsSource(ABC):
    @abstractmethod
    async def fetch_latest(self) -> list[RawNewsItem]: ...
