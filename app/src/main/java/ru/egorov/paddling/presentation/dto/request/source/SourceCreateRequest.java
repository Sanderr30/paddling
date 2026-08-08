package ru.egorov.paddling.presentation.dto.request.source;

// Тело POST /api/sources. slug задаётся явно (не генерируется из name) —
// так же, как раньше заводили источники в Liquibase-сидах, человек сам
// решает, как источник будет выглядеть в URL/логах.
public record SourceCreateRequest(String name, String slug, String baseUrl) {
}
