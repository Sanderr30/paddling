package ru.egorov.paddling.domain.model;

import java.net.URI;
import java.net.URISyntaxException;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;

public record Url(String value) {

    public Url {
        URI uri;
        try {
            uri = new URI(value);
        } catch (URISyntaxException | NullPointerException e) {
            throw new DomainValidationException("Невалидный URL: '" + value + "'");
        }
        boolean validScheme = "http".equals(uri.getScheme()) || "https".equals(uri.getScheme());
        if (!validScheme || uri.getHost() == null) {
            throw new DomainValidationException("Невалидный URL: '" + value + "'");
        }
    }

    @Override
    public String toString() {
        return value;
    }
}
