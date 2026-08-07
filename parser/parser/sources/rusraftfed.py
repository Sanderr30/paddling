from __future__ import annotations

import re
from datetime import datetime, timezone

from bs4 import BeautifulSoup

from parser.infrastructure import build_http_client
from parser.models import NewsCategory, RawNewsItem

NEWS_URL = "http://rusraftfed.ru/category/novosti-raftinga/"

_DATE_PATTERN = re.compile(r"^\d{2}\.\d{2}\.\d{4}$")
_IMAGE_URL_PATTERN = re.compile(r"url\(([^)]+)\)")

_CATEGORY_KEYWORDS: dict[NewsCategory, tuple[str, ...]] = {
    NewsCategory.COMPETITIONS: (
        "чемпионат",
        "первенств",
        "соревнован",
        "кубок",
        "турнир",
        "фестивал",
    ),
    NewsCategory.GEAR: ("снаряжен", "экипировк", "инвентар"),
    NewsCategory.WATER_LEVELS: ("уровень воды", "паводок", "попуск"),
    NewsCategory.ROUTES: ("маршрут", "сплав по", "поход"),
}


def _guess_category(text: str) -> NewsCategory:
    lowered = text.lower()
    for category, keywords in _CATEGORY_KEYWORDS.items():
        if any(keyword in lowered for keyword in keywords):
            return category
    return NewsCategory.GENERAL


def _parse_date(text: str) -> datetime:
    day, month, year = (int(part) for part in text.split("."))
    return datetime(year, month, day, tzinfo=timezone.utc)


def _extract_image_url(card) -> str | None:
    image_tag = card.find("div", class_="over_new_img")
    if image_tag is None or not image_tag.get("style"):
        return None

    match = _IMAGE_URL_PATTERN.search(image_tag["style"])
    if match is None:
        return None

    return match.group(1).strip("'\"")


def _parse_html(html: str) -> list[RawNewsItem]:
    soup = BeautifulSoup(html, "lxml")
    items: list[RawNewsItem] = []

    for card in soup.select("div.over_news_item"):
        link = next(
            (a for a in card.find_all("a", href=True) if a.get_text(strip=True)),
            None,
        )
        if link is None:
            continue

        date_span = next(
            (
                span
                for span in card.find_all("span")
                if _DATE_PATTERN.match(span.get_text(strip=True))
            ),
            None,
        )
        if date_span is None:
            continue

        summary_tag = card.find("p", class_=False)
        summary = summary_tag.get_text(strip=True).removesuffix("[…]").strip() if summary_tag else ""

        title = link.get_text(strip=True)

        items.append(
            RawNewsItem(
                title=title,
                url=link["href"],
                category=_guess_category(f"{title} {summary}"),
                published_at=_parse_date(date_span.get_text(strip=True)),
                summary=summary,
                image_url=_extract_image_url(card),
            )
        )

    return items


# Без общей абстрактной базы (была INewsSource из app/, теперь удалённого
# Python-ядра) — источник у нас пока один, заводить интерфейс ради одной
# реализации смысла нет. Единственное общее требование — async
# fetch_latest() -> list[RawNewsItem], закреплено соглашением в main.py.
class RusRaftFedNewsSource:
    async def fetch_latest(self) -> list[RawNewsItem]:
        async with build_http_client() as client:
            response = await client.get(NEWS_URL)
            response.raise_for_status()

        return _parse_html(response.text)
