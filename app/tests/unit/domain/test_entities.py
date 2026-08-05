from datetime import datetime, timezone
from uuid import uuid4

import pytest

from app.domain.entities import News, Source
from app.domain.exceptions import EmptyValueError
from app.domain.value_objects import NewsCategory, Slug, Url


def make_source(**overrides: object) -> Source:
    defaults: dict[str, object] = {
        "name": "Rafting.ru",
        "slug": Slug("rafting-ru"),
        "base_url": Url("https://rafting.ru"),
    }
    defaults.update(overrides)
    return Source(**defaults)  # type: ignore[arg-type]


def make_news(**overrides: object) -> News:
    defaults: dict[str, object] = {
        "title": "Открылся сплав по реке Белая",
        "url": Url("https://rafting.ru/news/1"),
        "source_id": uuid4(),
        "category": NewsCategory.ROUTES,
        "published_at": datetime.now(timezone.utc),
    }
    defaults.update(overrides)
    return News(**defaults)  # type: ignore[arg-type]


class TestSource:
    def test_created_active_by_default(self) -> None:
        assert make_source().is_active is True

    def test_activate_deactivate(self) -> None:
        source = make_source()
        source.deactivate()
        assert source.is_active is False
        source.activate()
        assert source.is_active is True

    def test_rejects_empty_name(self) -> None:
        with pytest.raises(EmptyValueError):
            make_source(name="   ")


class TestNews:
    def test_created_unpublished_by_default(self) -> None:
        assert make_news().is_published is False

    def test_publish_unpublish(self) -> None:
        news = make_news()
        news.publish()
        assert news.is_published is True
        news.unpublish()
        assert news.is_published is False

    def test_rejects_empty_title(self) -> None:
        with pytest.raises(EmptyValueError):
            make_news(title="   ")

    def test_optional_fields_have_sane_defaults(self) -> None:
        news = make_news()
        assert news.summary == ""
        assert news.image_url is None


class TestEntityEquality:
    def test_equal_by_id_even_if_fields_differ(self) -> None:
        shared_id = uuid4()
        first = make_news(id=shared_id, title="Заголовок 1")
        second = make_news(id=shared_id, title="Совсем другой заголовок")
        assert first == second
        assert hash(first) == hash(second)

    def test_not_equal_with_different_id(self) -> None:
        assert make_news() != make_news()

    def test_not_equal_across_entity_types(self) -> None:
        shared_id = uuid4()
        news = make_news(id=shared_id)
        source = make_source(id=shared_id)
        assert news != source
