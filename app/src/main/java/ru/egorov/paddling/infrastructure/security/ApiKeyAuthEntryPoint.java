package ru.egorov.paddling.infrastructure.security;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import java.time.LocalDateTime;
import org.springframework.http.HttpStatus;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.core.AuthenticationException;
import org.springframework.security.web.AuthenticationEntryPoint;
import org.springframework.security.web.access.AccessDeniedHandler;
import org.springframework.stereotype.Component;
import ru.egorov.paddling.presentation.dto.response.shared.ExceptionResponse;
import tools.jackson.databind.ObjectMapper;

// Без ключа/с неверным ключом Spring Security сам вернул бы голый 401/403
// без тела — здесь отдаём тот же {message, time}, что и
// GlobalExceptionHandler для доменных исключений, чтобы граница API была
// единообразной (клиенту не нужно разбирать два разных формата ошибок).
// AccessDeniedHandler пока фактически не срабатывает (ролей больше одной
// нет), но реализован для полноты контракта Spring Security.
@Component
public class ApiKeyAuthEntryPoint implements AuthenticationEntryPoint, AccessDeniedHandler {

    private final ObjectMapper objectMapper;

    public ApiKeyAuthEntryPoint(ObjectMapper objectMapper) {
        this.objectMapper = objectMapper;
    }

    @Override
    public void commence(
            HttpServletRequest request, HttpServletResponse response, AuthenticationException authException)
            throws IOException {
        writeError(response, HttpStatus.UNAUTHORIZED, "Требуется заголовок X-Api-Key");
    }

    @Override
    public void handle(
            HttpServletRequest request, HttpServletResponse response, AccessDeniedException accessDeniedException)
            throws IOException {
        writeError(response, HttpStatus.FORBIDDEN, "Доступ запрещён");
    }

    private void writeError(HttpServletResponse response, HttpStatus status, String message) throws IOException {
        response.setStatus(status.value());
        response.setContentType("application/json;charset=UTF-8");
        objectMapper.writeValue(response.getWriter(), new ExceptionResponse(message, LocalDateTime.now()));
    }
}
