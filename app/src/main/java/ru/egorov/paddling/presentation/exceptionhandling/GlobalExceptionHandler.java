package ru.egorov.paddling.presentation.exceptionhandling;

import java.time.LocalDateTime;
import java.util.stream.Collectors;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import ru.egorov.paddling.domain.exceptions.shared.AuthenticationFailedException;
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

    // POST /api/auth/login с неверным логином/паролем — не "не нашли
    // сущность" (404 сюда не подходит семантически) и не про попытку без
    // токена вообще (это ApiKeyAuthEntryPoint/401 без тела-исключения) —
    // отдельный случай: запрос дошёл, тело валидно, но предъявленные
    // credentials не подошли. Тоже 401, тот же формат {message, time}.
    @ExceptionHandler(AuthenticationFailedException.class)
    public ResponseEntity<ExceptionResponse> handleAuthenticationFailed(AuthenticationFailedException exception) {
        return ResponseEntity.status(HttpStatus.UNAUTHORIZED)
                .body(new ExceptionResponse(exception.getMessage(), LocalDateTime.now()));
    }

    // @Valid на *Request (см. presentation/dto/request/) кидает именно это
    // исключение, не DomainValidationException — другой источник (Jakarta
    // Bean Validation на границе HTTP, а не проверка внутри домена), но
    // тот же формат ответа, что и у остальных ошибок: единая граница API,
    // не два разных формата на две причины отказа.
    @ExceptionHandler(MethodArgumentNotValidException.class)
    public ResponseEntity<ExceptionResponse> handleInvalidRequestBody(MethodArgumentNotValidException exception) {
        String message = exception.getBindingResult().getFieldErrors().stream()
                .map(error -> error.getField() + ": " + error.getDefaultMessage())
                .collect(Collectors.joining("; "));
        return ResponseEntity.status(HttpStatus.BAD_REQUEST)
                .body(new ExceptionResponse(message, LocalDateTime.now()));
    }
}
