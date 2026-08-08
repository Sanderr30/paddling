package ru.egorov.paddling.infrastructure.security;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

class JwtServiceTest {

    // 32+ байт — минимум для HS256, тот же дефолт по длине, что и
    // "change-me..." в application.yml.
    private final JwtService jwtService = new JwtService("test-secret-test-secret-test-secret-32b");

    @Test
    void issuedTokenValidatesBackToSameUsername() {
        String token = jwtService.issueToken("admin");

        assertEquals("admin", jwtService.validateAndGetUsername(token).orElseThrow());
    }

    @Test
    void tamperedTokenIsRejected() {
        String token = jwtService.issueToken("admin");
        String tampered = token.substring(0, token.length() - 1) + (token.endsWith("a") ? "b" : "a");

        assertTrue(jwtService.validateAndGetUsername(tampered).isEmpty());
    }

    @Test
    void tokenSignedWithDifferentSecretIsRejected() {
        var otherService = new JwtService("another-secret-another-secret-32-bytes");
        String token = otherService.issueToken("admin");

        assertTrue(jwtService.validateAndGetUsername(token).isEmpty());
    }

    @Test
    void garbageStringIsRejected() {
        assertTrue(jwtService.validateAndGetUsername("not-a-jwt-at-all").isEmpty());
    }
}
