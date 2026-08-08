package ru.egorov.paddling.presentation.dto.request.news;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import java.time.Instant;
import java.util.UUID;
import ru.egorov.paddling.domain.model.NewsCategory;

// Тело POST /api/news — сюда parser/ (Python) шлёт то, что нашёл на
// сайте-источнике. category приходит как обычная строка ("COMPETITIONS" и
// т.п., Enum.name()) — тот же формат, что и в query-параметре
// GET /api/news?category=.
//
// title/url уже были защищены — News-конструктор/Url-конструктор кидают
// DomainValidationException на пустое/битое значение. category/publishedAt/
// sourceId защиты не имели вообще: null долетал до Hibernate/Postgres и
// падал сырым 500 на NOT NULL-констрейнте, а не понятным 400. Аннотации
// ниже — ровно эта прежде отсутствовавшая граница (см. GlobalExceptionHandler).
public record NewsIngestRequest(
        @NotBlank(message = "Поле 'title' не может быть пустым") String title,
        @NotBlank(message = "Поле 'url' не может быть пустым") String url,
        @NotNull(message = "Поле 'category' обязательно") NewsCategory category,
        @NotNull(message = "Поле 'publishedAt' обязательно") Instant publishedAt,
        String summary,
        String imageUrl,
        @NotNull(message = "Поле 'sourceId' обязательно") UUID sourceId) {
}
