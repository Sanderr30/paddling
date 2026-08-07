package ru.egorov.paddling.presentation.dto.request.news;

import java.time.Instant;
import java.util.UUID;
import ru.egorov.paddling.domain.model.NewsCategory;

// Тело POST /api/news — сюда parser/ (Python) шлёт то, что нашёл на
// сайте-источнике. category приходит как обычная строка ("COMPETITIONS" и
// т.п., Enum.name()) — тот же формат, что и в query-параметре
// GET /api/news?category=.
public record NewsIngestRequest(
        String title,
        String url,
        NewsCategory category,
        Instant publishedAt,
        String summary,
        String imageUrl,
        UUID sourceId) {
}
