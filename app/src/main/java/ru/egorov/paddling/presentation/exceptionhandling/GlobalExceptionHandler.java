package ru.egorov.paddling.presentation.exceptionhandling;

import java.time.LocalDateTime;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.exceptions.shared.EntityNotFoundException;
import ru.egorov.paddling.presentation.dto.response.shared.ExceptionResponse;

// В car dealership ExceptionResponse объявлен, но нигде не подключён к
// @ExceptionHandler — доменные исключения там утекали бы как сырой 500.
// Здесь реально связываем: это та же граница presentation-слоя, что была
// в Python-версии (NewsNotFoundError -> HTTPException(404)).
@RestControllerAdvice
public class GlobalExceptionHandler {

    @ExceptionHandler(EntityNotFoundException.class)
    public ResponseEntity<ExceptionResponse> handleNotFound(EntityNotFoundException exception) {
        return ResponseEntity.status(HttpStatus.NOT_FOUND)
                .body(new ExceptionResponse(exception.getMessage(), LocalDateTime.now()));
    }

    @ExceptionHandler(DomainValidationException.class)
    public ResponseEntity<ExceptionResponse> handleValidation(DomainValidationException exception) {
        return ResponseEntity.status(HttpStatus.BAD_REQUEST)
                .body(new ExceptionResponse(exception.getMessage(), LocalDateTime.now()));
    }
}
