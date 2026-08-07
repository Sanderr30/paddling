package ru.egorov.paddling.domain.exceptions;

public class EmptyValueException extends DomainException {

    private final String fieldName;

    public EmptyValueException(String fieldName) {
        super("Поле '" + fieldName + "' не может быть пустым");
        this.fieldName = fieldName;
    }

    public String getFieldName() {
        return fieldName;
    }
}
