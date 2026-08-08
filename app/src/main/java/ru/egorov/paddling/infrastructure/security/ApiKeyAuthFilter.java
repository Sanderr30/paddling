package ru.egorov.paddling.infrastructure.security;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.List;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

// Простейшая машинная авторизация: общий секрет в заголовке X-Api-Key.
// ⚠️ С появлением JwtAuthFilter (логин для /admin) область этого фильтра
// сузилась: раньше ключ годился на все write-эндпоинты, теперь — только
// на POST /api/news (ingest), единственное, что реально делает parser/.
// Человеку (в /admin) для publish/unpublish и CRUD источников теперь
// нужен логин, не ключ — см. JwtAuthFilter, SecurityConfig различает их
// через hasAuthority(ROLE_SERVICE/ROLE_ADMIN).
//
// Фильтр только ПРОСТАВЛЯЕТ аутентификацию, если ключ верный — само
// решение "пускать или нет" остаётся за SecurityConfig.authorizeHttpRequests,
// как и полагается в Spring Security (разделение "кто ты" и "что тебе можно").
@Component
public class ApiKeyAuthFilter extends OncePerRequestFilter {

    private static final String HEADER_NAME = "X-Api-Key";

    private final String expectedApiKey;

    public ApiKeyAuthFilter(@Value("${app.security.api-key}") String expectedApiKey) {
        this.expectedApiKey = expectedApiKey;
    }

    @Override
    protected void doFilterInternal(
            HttpServletRequest request, HttpServletResponse response, FilterChain filterChain)
            throws ServletException, IOException {
        String providedKey = request.getHeader(HEADER_NAME);
        if (providedKey != null && constantTimeEquals(providedKey, expectedApiKey)) {
            var authentication = new UsernamePasswordAuthenticationToken(
                    "api-client", null, List.of(new SimpleGrantedAuthority("ROLE_SERVICE")));
            SecurityContextHolder.getContext().setAuthentication(authentication);
        }
        filterChain.doFilter(request, response);
    }

    // Обычное String.equals() на секретах — известная дыра (timing attack):
    // сравнение обрывается на первом несовпавшем символе, по разнице во
    // времени ответа можно подбирать секрет посимвольно. MessageDigest.isEqual
    // всегда сравнивает за одно и то же время, независимо от того, где нашлось
    // расхождение.
    private boolean constantTimeEquals(String provided, String expected) {
        return MessageDigest.isEqual(
                provided.getBytes(StandardCharsets.UTF_8), expected.getBytes(StandardCharsets.UTF_8));
    }
}
