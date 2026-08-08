package ru.egorov.paddling.infrastructure.security;

import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import jakarta.servlet.FilterChain;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.springframework.security.core.context.SecurityContextHolder;

// Юнит-тест самого фильтра, без Spring-контекста (как остальные тесты в
// src/test/) — конструируем руками, мокаем servlet-объекты. URL-правила
// SecurityConfig (какие пути публичные/защищённые) здесь не проверяются:
// @WebMvcTest для этого живёт в отдельном модуле Spring Boot 4
// (spring-boot-webmvc-test), которого нет в офлайн-кэше — проверено
// вживую через bootRun+curl (см. app/README.md), не через сеть ради теста.
class ApiKeyAuthFilterTest {

    private final ApiKeyAuthFilter filter = new ApiKeyAuthFilter("correct-key");

    @AfterEach
    void clearSecurityContext() {
        SecurityContextHolder.clearContext();
    }

    @Test
    void authenticatesWhenApiKeyMatches() throws Exception {
        HttpServletRequest request = mock(HttpServletRequest.class);
        HttpServletResponse response = mock(HttpServletResponse.class);
        FilterChain filterChain = mock(FilterChain.class);
        when(request.getHeader("X-Api-Key")).thenReturn("correct-key");

        filter.doFilter(request, response, filterChain);

        assertNotNull(SecurityContextHolder.getContext().getAuthentication());
        verify(filterChain).doFilter(request, response);
    }

    @Test
    void doesNotAuthenticateWhenApiKeyIsWrong() throws Exception {
        HttpServletRequest request = mock(HttpServletRequest.class);
        HttpServletResponse response = mock(HttpServletResponse.class);
        FilterChain filterChain = mock(FilterChain.class);
        when(request.getHeader("X-Api-Key")).thenReturn("wrong-key");

        filter.doFilter(request, response, filterChain);

        // Фильтр сам не отклоняет запрос (401/403) — только не проставляет
        // аутентификацию. Отклонение — забота authorizeHttpRequests в
        // SecurityConfig, разделение ответственности как принято в Spring
        // Security ("кто ты" отдельно от "что тебе можно").
        assertNull(SecurityContextHolder.getContext().getAuthentication());
        verify(filterChain).doFilter(request, response);
    }

    @Test
    void doesNotAuthenticateWhenHeaderIsMissing() throws Exception {
        HttpServletRequest request = mock(HttpServletRequest.class);
        HttpServletResponse response = mock(HttpServletResponse.class);
        FilterChain filterChain = mock(FilterChain.class);
        when(request.getHeader("X-Api-Key")).thenReturn(null);

        filter.doFilter(request, response, filterChain);

        assertNull(SecurityContextHolder.getContext().getAuthentication());
        verify(filterChain).doFilter(request, response);
    }
}
