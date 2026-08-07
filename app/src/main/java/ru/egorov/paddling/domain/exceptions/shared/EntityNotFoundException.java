package ru.egorov.paddling.domain.exceptions.shared;

public class EntityNotFoundException extends RuntimeException {

    public EntityNotFoundException(String exceptionMessage) {
        super(exceptionMessage);
    }
}
