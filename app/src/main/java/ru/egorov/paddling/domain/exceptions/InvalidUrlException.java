package ru.egorov.paddling.domain.exceptions;

public class InvalidUrlException extends DomainException {

    private final String value;

    public InvalidUrlException(String value) {
        super("Невалидный URL: '" + value + "'");
        this.value = value;
    }

    public String getValue() {
        return value;
    }
}
