from __future__ import annotations

from datetime import datetime
from uuid import UUID, uuid4

from sqlalchemy import Boolean, DateTime, ForeignKey, Index, String, Text, func
from sqlalchemy import Enum as SqlEnum
from sqlalchemy.dialects.postgresql import UUID as PgUUID
from sqlalchemy.orm import Mapped, mapped_column

from app.domain.value_objects import NewsCategory
from app.infrastructure.database.base import Base

# Postgres enum-тип хранит .value ("competitions", "gear", ...), а не .name
# ("COMPETITIONS", ...) — совпадает с news_category в schema.dbml.
_NewsCategoryDb = SqlEnum(
    NewsCategory,
    name="news_category",
    values_callable=lambda enum_cls: [member.value for member in enum_cls],
)


class NewsModel(Base):
    __tablename__ = "news"
    __table_args__ = (
        Index("ix_news_is_published_published_at", "is_published", "published_at"),
        Index("ix_news_category", "category"),
    )

    id: Mapped[UUID] = mapped_column(PgUUID(as_uuid=True), primary_key=True, default=uuid4)
    title: Mapped[str] = mapped_column(String, nullable=False)
    url: Mapped[str] = mapped_column(String, nullable=False, unique=True)
    # Только id источника, без relationship() на SourceModel — намеренно:
    # domain.News тоже хранит просто source_id, а не вложенный Source.
    # Так мы не тащим за собой ленивую/жадную подгрузку связи и не наступаем
    # на N+1, который разбирали на примере Car.carModel в Java-проекте.
    source_id: Mapped[UUID] = mapped_column(
        PgUUID(as_uuid=True),
        ForeignKey("sources.id", ondelete="RESTRICT"),
        nullable=False,
    )
    category: Mapped[NewsCategory] = mapped_column(_NewsCategoryDb, nullable=False)
    published_at: Mapped[datetime] = mapped_column(DateTime(timezone=True), nullable=False)
    summary: Mapped[str] = mapped_column(Text, nullable=False, default="")
    image_url: Mapped[str | None] = mapped_column(String, nullable=True)
    fetched_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True),
        server_default=func.now(),
        nullable=False,
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True),
        server_default=func.now(),
        onupdate=func.now(),
        nullable=False,
    )
    is_published: Mapped[bool] = mapped_column(Boolean, nullable=False, default=False)
