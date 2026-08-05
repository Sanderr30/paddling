import pytest

from app.domain.exceptions import InvalidSlugError, InvalidUrlError
from app.domain.value_objects import NewsCategory, Slug, Url


class TestUrl:
    def test_accepts_valid_http_url(self) -> None:
        url = Url("https://rafting.ru/news/1")
        assert str(url) == "https://rafting.ru/news/1"

    @pytest.mark.parametrize(
        "value",
        ["not-a-url", "ftp://rafting.ru", "//rafting.ru", ""],
    )
    def test_rejects_invalid_url(self, value: str) -> None:
        with pytest.raises(InvalidUrlError):
            Url(value)

    def test_is_immutable(self) -> None:
        url = Url("https://rafting.ru")
        with pytest.raises(AttributeError):
            url.value = "https://other.ru"  # type: ignore[misc]

    def test_equal_by_value(self) -> None:
        assert Url("https://rafting.ru") == Url("https://rafting.ru")


class TestSlug:
    def test_accepts_valid_slug(self) -> None:
        assert str(Slug("rafting-ru")) == "rafting-ru"

    @pytest.mark.parametrize(
        "value",
        ["Rafting-Ru", "rafting_ru", "rafting--ru", "-rafting", "rafting-", ""],
    )
    def test_rejects_invalid_slug(self, value: str) -> None:
        with pytest.raises(InvalidSlugError):
            Slug(value)


class TestNewsCategory:
    def test_is_a_plain_string_value(self) -> None:
        # NewsCategory наследует str — удобно сериализовать в JSON/БД напрямую.
        assert NewsCategory.ROUTES == "routes"
        assert NewsCategory.ROUTES.value == "routes"
