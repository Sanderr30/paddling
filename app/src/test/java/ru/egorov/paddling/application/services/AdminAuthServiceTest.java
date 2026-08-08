package ru.egorov.paddling.application.services;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertThrows;

import org.junit.jupiter.api.Test;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;
import ru.egorov.paddling.domain.entities.AdminUser;
import ru.egorov.paddling.domain.exceptions.shared.AuthenticationFailedException;
import ru.egorov.paddling.domain.model.id.AdminUserId;
import ru.egorov.paddling.infrastructure.security.JwtService;

class AdminAuthServiceTest {

    private final BCryptPasswordEncoder passwordEncoder = new BCryptPasswordEncoder();
    private final JwtService jwtService = new JwtService("test-secret-test-secret-test-secret-32b");

    private FakeAdminUserRepository repoWithAdmin(String username, String rawPassword) {
        var repo = new FakeAdminUserRepository();
        repo.saveAdminUser(new AdminUser(AdminUserId.newId(), username, passwordEncoder.encode(rawPassword)));
        return repo;
    }

    @Test
    void correctCredentialsIssueValidToken() {
        var repo = repoWithAdmin("admin", "secret-password");
        var service = new AdminAuthService(repo, passwordEncoder, jwtService);

        String token = service.login("admin", "secret-password");

        assertNotNull(token);
        assertEquals("admin", jwtService.validateAndGetUsername(token).orElseThrow());
    }

    @Test
    void wrongPasswordIsRejected() {
        var repo = repoWithAdmin("admin", "secret-password");
        var service = new AdminAuthService(repo, passwordEncoder, jwtService);

        assertThrows(AuthenticationFailedException.class, () -> service.login("admin", "wrong-password"));
    }

    @Test
    void unknownUsernameIsRejected() {
        var repo = new FakeAdminUserRepository();
        var service = new AdminAuthService(repo, passwordEncoder, jwtService);

        assertThrows(AuthenticationFailedException.class, () -> service.login("nobody", "anything"));
    }
}
