package ru.egorov.paddling.presentation.dto.request.source;

// Тело PUT /api/sources/{id} — полная замена name/baseUrl (не partial
// PATCH: оба поля обязательны, иначе пришлось бы различать "не прислали"
// от "прислали null", а это лишняя сложность ради двух полей). slug не
// редактируется — это скорее идентификатор источника, чем изменяемая
// характеристика; active меняется отдельными эндпоинтами
// (activate/deactivate), не здесь.
public record SourceUpdateRequest(String name, String baseUrl) {
}
