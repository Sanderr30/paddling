package ru.egorov.paddling.domain.model;

import jakarta.persistence.Embeddable;
import java.util.regex.Pattern;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;

@Embeddable
public record Slug(String value) {

    private static final Pattern SLUG_PATTERN = Pattern.compile("^[a-z0-9]+(-[a-z0-9]+)*$");

    public Slug {
        if (value == null || !SLUG_PATTERN.matcher(value).matches()) {
            throw new DomainValidationException("Невалидный slug: '" + value + "'");
        }
    }

    @Override
    public String toString() {
        return value;
    }
}
