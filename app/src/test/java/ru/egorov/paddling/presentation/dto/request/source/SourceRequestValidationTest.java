package ru.egorov.paddling.presentation.dto.request.source;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import jakarta.validation.Validation;
import jakarta.validation.Validator;
import org.junit.jupiter.api.Nested;
import org.junit.jupiter.api.Test;

// См. NewsIngestRequestValidationTest — тот же подход (чистый Jakarta
// Validation API, без Spring-контекста).
class SourceRequestValidationTest {

    private static final Validator VALIDATOR = Validation.buildDefaultValidatorFactory().getValidator();

    @Nested
    class Create {

        @Test
        void validRequestHasNoViolations() {
            var request = new SourceCreateRequest("Имя", "slug", "https://example.com");
            assertTrue(VALIDATOR.validate(request).isEmpty());
        }

        @Test
        void blankNameIsRejected() {
            var request = new SourceCreateRequest("  ", "slug", "https://example.com");
            assertEquals(1, VALIDATOR.validate(request).size());
        }

        @Test
        void blankSlugIsRejected() {
            var request = new SourceCreateRequest("Имя", "", "https://example.com");
            assertEquals(1, VALIDATOR.validate(request).size());
        }

        @Test
        void blankBaseUrlIsRejected() {
            var request = new SourceCreateRequest("Имя", "slug", null);
            assertEquals(1, VALIDATOR.validate(request).size());
        }
    }

    @Nested
    class Update {

        @Test
        void validRequestHasNoViolations() {
            var request = new SourceUpdateRequest("Имя", "https://example.com");
            assertTrue(VALIDATOR.validate(request).isEmpty());
        }

        @Test
        void blankNameIsRejected() {
            var request = new SourceUpdateRequest(null, "https://example.com");
            assertEquals(1, VALIDATOR.validate(request).size());
        }

        @Test
        void blankBaseUrlIsRejected() {
            var request = new SourceUpdateRequest("Имя", "   ");
            assertEquals(1, VALIDATOR.validate(request).size());
        }
    }
}
