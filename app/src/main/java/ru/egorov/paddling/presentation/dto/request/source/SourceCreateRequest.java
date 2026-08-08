package ru.egorov.paddling.presentation.dto.request.source;

import jakarta.validation.constraints.NotBlank;

// Тело POST /api/sources. slug задаётся явно (не генерируется из name) —
// так же, как раньше заводили источники в Liquibase-сидах, человек сам
// решает, как источник будет выглядеть в URL/логах.
//
// Все три поля и так были бы отловлены глубже (name — в конструкторе
// Source, slug/baseUrl — в конструкторах Slug/Url), но там это была бы
// DomainValidationException уже после захода в сервис. @NotBlank даёт тот
// же результат раньше, на границе HTTP, и тем же способом, что и
// остальные *Request в проекте — не точечная заплатка, а системная практика
// (как в car dealership).
public record SourceCreateRequest(
        @NotBlank(message = "Поле 'name' не может быть пустым") String name,
        @NotBlank(message = "Поле 'slug' не может быть пустым") String slug,
        @NotBlank(message = "Поле 'baseUrl' не может быть пустым") String baseUrl) {
}
