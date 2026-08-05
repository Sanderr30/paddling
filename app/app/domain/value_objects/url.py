from __future__ import annotations

from dataclasses import dataclass
from urllib.parse import urlparse

from app.domain.exceptions import InvalidUrlError


@dataclass(frozen=True, slots=True)
class Url:
    
    value: str

    def __post_init__(self) -> None:
        parsed = urlparse(self.value)
        if parsed.scheme not in ("http", "https") or not parsed.netloc:
            raise InvalidUrlError(self.value)

    def __str__(self) -> str:
        return self.value
