package ru.egorov.paddling.domain.exceptions;

public class InvalidSlugException extends DomainException {

    private final String value;

    public InvalidSlugException(String value) {
        super("Невалидный slug: '" + value + "'");
        this.value = value;
    }

    public String getValue() {
        return value;
    }
}
