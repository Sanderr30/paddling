from __future__ import annotations

from abc import ABC, abstractmethod

from app.domain.entities import News


class INotifier(ABC):
    @abstractmethod
    async def notify_new_news(self, news: News) -> None: ...
