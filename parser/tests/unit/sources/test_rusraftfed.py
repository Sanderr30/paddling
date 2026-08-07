from datetime import datetime, timezone
from pathlib import Path

from app.domain.value_objects import NewsCategory
from parser.sources.rusraftfed import _parse_html

_FIXTURE = Path(__file__).resolve().parents[2] / "fixtures" / "rusraftfed_news.html"


def load_fixture() -> str:
    return _FIXTURE.read_text(encoding="utf-8")


class TestParseHtml:
    def test_parses_all_cards(self) -> None:
        items = _parse_html(load_fixture())
        assert len(items) == 3

    def test_parses_title_and_url(self) -> None:
        items = _parse_html(load_fixture())
        first = items[0]
        assert first.title == "К вашему вниманию!"
        assert str(first.url) == "http://rusraftfed.ru/2026/07/19/k-vashemu-vnimaniju-3/"

    def test_parses_date(self) -> None:
        items = _parse_html(load_fixture())
        assert items[0].published_at == datetime(2026, 7, 19, tzinfo=timezone.utc)
        assert items[1].published_at == datetime(2026, 5, 18, tzinfo=timezone.utc)

    def test_parses_summary_without_trailing_ellipsis_marker(self) -> None:
        items = _parse_html(load_fixture())
        assert items[0].summary.startswith("В разделе «Положения и регламенты 2026»")
        assert "[…]" not in items[0].summary

    def test_parses_image_url(self) -> None:
        items = _parse_html(load_fixture())
        assert str(items[0].image_url) == "http://rusraftfed.ru/wp-content/uploads/2026/07/Novosti-1.png"

    def test_guesses_competitions_category_from_title(self) -> None:
        items = _parse_html(load_fixture())
        assert items[1].category == NewsCategory.COMPETITIONS  # "Чемпионат..." в заголовке

    def test_handles_card_without_image_and_summary(self) -> None:
        items = _parse_html(load_fixture())
        third = items[2]
        assert third.title == "Без картинки — тоже должно работать"
        assert third.image_url is None
        assert third.summary == ""
        assert third.category == NewsCategory.GENERAL
