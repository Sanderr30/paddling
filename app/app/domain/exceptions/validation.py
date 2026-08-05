from __future__ import annotations

from app.domain.exceptions.base import DomainError


class InvalidUrlError(DomainError):

    def __init__(self, value: str) -> None:
        super().__init__(f"Невалидный URL: {value!r}")
        self.value = value


class InvalidSlugError(DomainError):

    def __init__(self, value: str) -> None:
        super().__init__(f"Невалидный slug: {value!r}")
        self.value = value


class EmptyValueError(DomainError):

    def __init__(self, field_name: str) -> None:
        super().__init__(f"Поле {field_name!r} не может быть пустым")
        self.field_name = field_name
