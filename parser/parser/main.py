from __future__ import annotations

import asyncio
import logging

from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine

from app.application.interfaces import INewsRepository, INewsSource
from app.application.use_cases import SaveParsedNewsUseCase
from app.domain.entities import Source
from app.infrastructure.database.repositories import (
    SqlAlchemyNewsRepository,
    SqlAlchemySourceRepository,
)
from parser.config import get_settings
from parser.sources import RusRaftFedNewsSource

logger = logging.getLogger(__name__)

_SOURCES_BY_SLUG: dict[str, type[INewsSource]] = {
    "rusraftfed": RusRaftFedNewsSource,
}


async def _process_source(source: Source, news_repository: INewsRepository) -> None:
    source_cls = _SOURCES_BY_SLUG.get(str(source.slug))
    if source_cls is None:
        logger.warning(
            "Нет реализации парсера для источника %r (slug=%s), пропускаю",
            source.name,
            source.slug,
        )
        return

    raw_items = await source_cls().fetch_latest()
    logger.info("%s: найдено %d материалов", source.name, len(raw_items))

    save_use_case = SaveParsedNewsUseCase(news_repository)
    saved = 0
    for raw_item in raw_items:
        is_new = await news_repository.get_by_url(raw_item.url) is None
        await save_use_case.execute(raw_item=raw_item, source_id=source.id)
        saved += int(is_new)

    logger.info("%s: сохранено новых — %d из %d", source.name, saved, len(raw_items))


async def main() -> None:
    logging.basicConfig(level=logging.INFO)
    settings = get_settings()
    engine = create_async_engine(settings.database_url)
    session_factory = async_sessionmaker(engine, expire_on_commit=False)

    async with session_factory() as session:
        await _run(session)

    await engine.dispose()


async def _run(session: AsyncSession) -> None:
    source_repository = SqlAlchemySourceRepository(session)
    news_repository = SqlAlchemyNewsRepository(session)

    active_sources = await source_repository.list_active()
    logger.info("Активных источников: %d", len(active_sources))

    for source in active_sources:
        try:
            await _process_source(source, news_repository)
            await session.commit()
        except Exception:
            logger.exception("Ошибка при обработке источника %s", source.name)
            await session.rollback()


if __name__ == "__main__":
    asyncio.run(main())
