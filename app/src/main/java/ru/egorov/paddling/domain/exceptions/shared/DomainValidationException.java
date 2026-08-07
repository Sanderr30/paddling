package ru.egorov.paddling.domain.exceptions.shared;

public class DomainValidationException extends RuntimeException {

    public DomainValidationException(String exceptionMessage) {
        super(exceptionMessage);
    }
}
