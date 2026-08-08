package ru.egorov.paddling.domain.exceptions.shared;

// Живёт здесь, а не в infrastructure/security/, хотя "логин" — не
// доменное понятие: presentation/ (GlobalExceptionHandler) не должен
// зависеть от infrastructure/, а domain/exceptions/shared/ — то общее
// место, от которого разрешено зависеть обоим (тот же приём, что и с
// EntityNotFoundException/DomainValidationException).
public class AuthenticationFailedException extends RuntimeException {

    public AuthenticationFailedException(String exceptionMessage) {
        super(exceptionMessage);
    }
}
