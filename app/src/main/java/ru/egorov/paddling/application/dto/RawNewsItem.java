package ru.egorov.paddling.application.dto;

import java.time.Instant;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

public record RawNewsItem(
        String title,
        Url url,
        NewsCategory category,
        Instant publishedAt,
        String summary,
        Url imageUrl) {
}
