from datetime import datetime, timezone
from uuid import uuid4

import pytest

from app.application.dto import RawNewsItem
from app.application.use_cases import (
    ListPublishedNewsUseCase,
    PublishNewsUseCase,
    SaveParsedNewsUseCase,
    UnpublishNewsUseCase,
)
from app.domain.exceptions import NewsNotFoundError
from app.domain.value_objects import NewsCategory, Url

from .fakes import FakeNewsRepository


def make_raw_item(**overrides: object) -> RawNewsItem:
    defaults: dict[str, object] = {
        "title": "Открылся сплав по реке Белая",
        "url": Url("https://rafting.ru/news/1"),
        "category": NewsCategory.ROUTES,
        "published_at": datetime.now(timezone.utc),
    }
    defaults.update(overrides)
    return RawNewsItem(**defaults)  # type: ignore[arg-type]


class TestSaveParsedNewsUseCase:
    async def test_saves_new_news_auto_published(self) -> None:
        repo = FakeNewsRepository()
        use_case = SaveParsedNewsUseCase(repo)
        source_id = uuid4()

        news = await use_case.execute(raw_item=make_raw_item(), source_id=source_id)

        assert await repo.get_by_id(news.id) is not None
        assert news.source_id == source_id
        assert news.is_published is True  # MVP: без модерации, публикуется сразу

    async def test_deduplicates_by_url(self) -> None:
        repo = FakeNewsRepository()
        use_case = SaveParsedNewsUseCase(repo)
        source_id = uuid4()
        raw_item = make_raw_item()

        first = await use_case.execute(raw_item=raw_item, source_id=source_id)
        second = await use_case.execute(raw_item=raw_item, source_id=source_id)

        assert first.id == second.id
        assert len(await repo.list_published()) == 1  # не два экземпляра одной новости


class TestPublishUnpublishNewsUseCase:
    async def test_publish_marks_news_as_published(self) -> None:
        repo = FakeNewsRepository()
        news = await SaveParsedNewsUseCase(repo).execute(
            raw_item=make_raw_item(), source_id=uuid4()
        )
        await UnpublishNewsUseCase(repo).execute(news_id=news.id)  # сначала скрыли

        published = await PublishNewsUseCase(repo).execute(news_id=news.id)

        assert published.is_published is True
        assert (await repo.get_by_id(news.id)).is_published is True  # type: ignore[union-attr]

    async def test_unpublish_marks_news_as_unpublished(self) -> None:
        repo = FakeNewsRepository()
        news = await SaveParsedNewsUseCase(repo).execute(
            raw_item=make_raw_item(), source_id=uuid4()
        )

        unpublished = await UnpublishNewsUseCase(repo).execute(news_id=news.id)

        assert unpublished.is_published is False

    async def test_publish_raises_when_news_not_found(self) -> None:
        repo = FakeNewsRepository()

        with pytest.raises(NewsNotFoundError):
            await PublishNewsUseCase(repo).execute(news_id=uuid4())


class TestListPublishedNewsUseCase:
    async def test_lists_only_published_ordered_by_newest_first(self) -> None:
        repo = FakeNewsRepository()
        source_id = uuid4()
        save = SaveParsedNewsUseCase(repo)

        older = await save.execute(
            raw_item=make_raw_item(
                url=Url("https://rafting.ru/news/old"),
                published_at=datetime(2026, 1, 1, tzinfo=timezone.utc),
            ),
            source_id=source_id,
        )
        newer = await save.execute(
            raw_item=make_raw_item(
                url=Url("https://rafting.ru/news/new"),
                published_at=datetime(2026, 6, 1, tzinfo=timezone.utc),
            ),
            source_id=source_id,
        )
        hidden = await save.execute(
            raw_item=make_raw_item(url=Url("https://rafting.ru/news/hidden")),
            source_id=source_id,
        )
        await UnpublishNewsUseCase(repo).execute(news_id=hidden.id)  # вручную скрытая

        result = await ListPublishedNewsUseCase(repo).execute()

        assert [n.id for n in result] == [newer.id, older.id]

    async def test_filters_by_category(self) -> None:
        repo = FakeNewsRepository()
        save = SaveParsedNewsUseCase(repo)

        gear_news = await save.execute(
            raw_item=make_raw_item(
                url=Url("https://rafting.ru/news/gear"), category=NewsCategory.GEAR
            ),
            source_id=uuid4(),
        )
        await save.execute(
            raw_item=make_raw_item(
                url=Url("https://rafting.ru/news/routes"), category=NewsCategory.ROUTES
            ),
            source_id=uuid4(),
        )

        result = await ListPublishedNewsUseCase(repo).execute(category=NewsCategory.GEAR)

        assert [n.id for n in result] == [gear_news.id]
