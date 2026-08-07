package ru.egorov.paddling.domain.model;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;

class UrlTest {

    @Test
    void acceptsValidHttpUrl() {
        var url = new Url("https://rafting.ru/news/1");
        assertEquals("https://rafting.ru/news/1", url.toString());
    }

    @ParameterizedTest
    @ValueSource(strings = {"not-a-url", "ftp://rafting.ru", "//rafting.ru", ""})
    void rejectsInvalidUrl(String value) {
        assertThrows(DomainValidationException.class, () -> new Url(value));
    }

    @Test
    void equalByValue() {
        assertEquals(new Url("https://rafting.ru"), new Url("https://rafting.ru"));
    }
}
