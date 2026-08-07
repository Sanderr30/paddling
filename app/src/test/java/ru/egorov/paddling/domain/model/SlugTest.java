package ru.egorov.paddling.domain.model;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;

class SlugTest {

    @Test
    void acceptsValidSlug() {
        assertEquals("rafting-ru", new Slug("rafting-ru").toString());
    }

    @ParameterizedTest
    @ValueSource(strings = {"Rafting-Ru", "rafting_ru", "rafting--ru", "-rafting", "rafting-", ""})
    void rejectsInvalidSlug(String value) {
        assertThrows(DomainValidationException.class, () -> new Slug(value));
    }
}
