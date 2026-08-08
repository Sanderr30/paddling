package ru.egorov.paddling.infrastructure.security;

import io.jsonwebtoken.JwtException;
import io.jsonwebtoken.Jwts;
import io.jsonwebtoken.security.Keys;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;
import java.util.Date;
import java.util.Optional;
import javax.crypto.SecretKey;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

// Самовыпущенный JWT (HS256) — мы сами и выдаём токен при логине, и
// проверяем его на каждом запросе, никакого внешнего identity-провайдера
// (Keycloak и т.п., как в референс-проекте) нет и не планируется —
// не тот масштаб (один админ). jjwt, не spring-security-oauth2-jose:
// та экосистема заточена под внешние JWK-эндпоинты, для самовыпущенных
// токенов пришлось бы обходить её автоконфигурацию, а не пользоваться ей.
@Component
public class JwtService {

    private static final Duration TOKEN_VALIDITY = Duration.ofHours(12);

    private final SecretKey key;

    public JwtService(@Value("${app.security.jwt-secret}") String secret) {
        this.key = Keys.hmacShaKeyFor(secret.getBytes(StandardCharsets.UTF_8));
    }

    public String issueToken(String username) {
        Instant now = Instant.now();
        return Jwts.builder()
                .subject(username)
                .issuedAt(Date.from(now))
                .expiration(Date.from(now.plus(TOKEN_VALIDITY)))
                .signWith(key)
                .compact();
    }

    // Optional, не exception naружу — вызывающему (JwtAuthFilter) не важно,
    // ПОЧЕМУ токен плохой (просрочен/подделан/битый формат), только что он
    // невалиден. Фильтр сам не отклоняет запрос на этом — см. ApiKeyAuthFilter
    // за тем же разделением ответственности.
    public Optional<String> validateAndGetUsername(String token) {
        try {
            var claims = Jwts.parser().verifyWith(key).build().parseSignedClaims(token).getPayload();
            return Optional.of(claims.getSubject());
        } catch (JwtException | IllegalArgumentException exception) {
            return Optional.empty();
        }
    }
}
