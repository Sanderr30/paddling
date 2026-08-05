from __future__ import annotations

import re
from dataclasses import dataclass

from app.domain.exceptions import InvalidSlugError

_SLUG_PATTERN = re.compile(r"^[a-z0-9]+(-[a-z0-9]+)*$")


@dataclass(frozen=True, slots=True)
class Slug:

    value: str

    def __post_init__(self) -> None:
        if not _SLUG_PATTERN.match(self.value):
            raise InvalidSlugError(self.value)

    def __str__(self) -> str:
        return self.value
