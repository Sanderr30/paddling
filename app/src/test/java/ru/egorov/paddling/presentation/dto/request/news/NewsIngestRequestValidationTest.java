package ru.egorov.paddling.presentation.dto.request.news;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import jakarta.validation.Validation;
import jakarta.validation.Validator;
import java.time.Instant;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.model.NewsCategory;

// Без Spring-контекста (@WebMvcTest недоступен офлайн в этой версии
// Spring Boot — см. app/README.md) — чистый Jakarta Validation API, тот
// же валидатор, что реально использует Spring внутри @Valid. Проверяет
// саму разметку аннотаций на record'е; то, что @Valid реально подключён
// в контроллере и даёт 400 с телом {message, time} — проверено вживую
// curl'ом (см. app/README.md).
class NewsIngestRequestValidationTest {

    private static final Validator VALIDATOR = Validation.buildDefaultValidatorFactory().getValidator();
    private static final String VALID_URL = "https://rafting.ru/news/1";

    @Test
    void validRequestHasNoViolations() {
        var request = new NewsIngestRequest(
                "Заголовок", VALID_URL, NewsCategory.ROUTES, Instant.now(), "Текст", null, UUID.randomUUID());

        assertTrue(VALIDATOR.validate(request).isEmpty());
    }

    @Test
    void blankTitleIsRejected() {
        var request = new NewsIngestRequest(
                "   ", VALID_URL, NewsCategory.ROUTES, Instant.now(), "", null, UUID.randomUUID());

        var violations = VALIDATOR.validate(request);

        assertEquals(1, violations.size());
        assertEquals("title", violations.iterator().next().getPropertyPath().toString());
    }

    @Test
    void blankUrlIsRejected() {
        var request = new NewsIngestRequest(
                "Заголовок", "  ", NewsCategory.ROUTES, Instant.now(), "", null, UUID.randomUUID());

        assertEquals(1, VALIDATOR.validate(request).size());
    }

    @Test
    void nullCategoryIsRejected() {
        var request = new NewsIngestRequest(
                "Заголовок", VALID_URL, null, Instant.now(), "", null, UUID.randomUUID());

        assertEquals(1, VALIDATOR.validate(request).size());
    }

    @Test
    void nullPublishedAtIsRejected() {
        var request = new NewsIngestRequest(
                "Заголовок", VALID_URL, NewsCategory.ROUTES, null, "", null, UUID.randomUUID());

        assertEquals(1, VALIDATOR.validate(request).size());
    }

    @Test
    void nullSourceIdIsRejected() {
        var request = new NewsIngestRequest(
                "Заголовок", VALID_URL, NewsCategory.ROUTES, Instant.now(), "", null, null);

        assertEquals(1, VALIDATOR.validate(request).size());
    }

    @Test
    void nullOrBlankSummaryAndImageUrlAreAllowed() {
        // summary/imageUrl намеренно без @NotBlank/@NotNull — News-конструктор
        // сам подставляет "" для null summary, imageUrl вообще опционален.
        var request = new NewsIngestRequest(
                "Заголовок", VALID_URL, NewsCategory.ROUTES, Instant.now(), null, null, UUID.randomUUID());

        assertTrue(VALIDATOR.validate(request).isEmpty());
    }
}
