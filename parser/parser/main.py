from __future__ import annotations

import asyncio
import logging

from parser.infrastructure.backend_client import BackendSource, ingest_news, list_active_sources
from parser.sources import RusRaftFedNewsSource

logger = logging.getLogger(__name__)

_SOURCES_BY_SLUG: dict[str, type[RusRaftFedNewsSource]] = {
    "rusraftfed": RusRaftFedNewsSource,
}


async def _process_source(source: BackendSource) -> None:
    source_cls = _SOURCES_BY_SLUG.get(source.slug)
    if source_cls is None:
        logger.warning(
            "Нет реализации парсера для источника %r (slug=%s), пропускаю",
            source.name,
            source.slug,
        )
        return

    raw_items = await source_cls().fetch_latest()
    logger.info("%s: найдено %d материалов", source.name, len(raw_items))

    sent = 0
    for raw_item in raw_items:
        try:
            await ingest_news(raw_item, source.id)
            sent += 1
        except Exception:
            # Одна плохая новость (например, невалидный url — бэкенд
            # ответит 400) не должна валить весь прогон источника.
            logger.exception("Не удалось отправить %r на бэкенд", raw_item.title)

    logger.info("%s: отправлено на бэкенд %d из %d", source.name, sent, len(raw_items))


async def main() -> None:
    logging.basicConfig(level=logging.INFO)

    active_sources = await list_active_sources()
    logger.info("Активных источников: %d", len(active_sources))

    for source in active_sources:
        try:
            await _process_source(source)
        except Exception:
            logger.exception("Ошибка при обработке источника %s", source.name)


if __name__ == "__main__":
    asyncio.run(main())
