package ru.egorov.paddling.presentation.dto.request.news;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import ru.egorov.paddling.domain.model.NewsCategory;

// Тело PUT /api/news/{id} — правка того, что парсер мог угадать неверно
// (title/category/summary/imageUrl), не полная замена новости: url,
// sourceId, publishedAt не редактируются — url участвует в дедупе,
// менять его через этот эндпоинт значило бы разрешить незаметно
// "переселить" новость на другой адрес; publishedAt/sourceId вообще не
// то, что обычно правят руками после публикации.
public record NewsUpdateRequest(
        @NotBlank(message = "Поле 'title' не может быть пустым") String title,
        @NotNull(message = "Поле 'category' обязательно") NewsCategory category,
        String summary,
        String imageUrl) {
}
