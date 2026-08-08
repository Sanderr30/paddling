package ru.egorov.paddling.infrastructure.security;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.ApplicationArguments;
import org.springframework.boot.ApplicationRunner;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Component;
import ru.egorov.paddling.application.abstractions.AdminUserRepository;
import ru.egorov.paddling.domain.entities.AdminUser;
import ru.egorov.paddling.domain.model.id.AdminUserId;

// Регистрации нет и не планируется — единственный админ заводится сам,
// на старте, из переменных окружения (ADMIN_USERNAME/ADMIN_PASSWORD, тот
// же "change-me"-дефолт для dev, что и у app.security.api-key). Если
// аккаунт с таким username уже есть — ничего не делает: не перезаписывает
// пароль при каждом рестарте (иначе руками сменённый пароль слетал бы
// обратно на дефолтный при следующем деплое).
@Component
public class AdminUserBootstrap implements ApplicationRunner {

    private final AdminUserRepository adminUserRepository;
    private final PasswordEncoder passwordEncoder;
    private final String bootstrapUsername;
    private final String bootstrapPassword;

    public AdminUserBootstrap(
            AdminUserRepository adminUserRepository,
            PasswordEncoder passwordEncoder,
            @Value("${app.security.admin-username}") String bootstrapUsername,
            @Value("${app.security.admin-password}") String bootstrapPassword) {
        this.adminUserRepository = adminUserRepository;
        this.passwordEncoder = passwordEncoder;
        this.bootstrapUsername = bootstrapUsername;
        this.bootstrapPassword = bootstrapPassword;
    }

    @Override
    public void run(ApplicationArguments args) {
        if (adminUserRepository.findByUsername(bootstrapUsername).isEmpty()) {
            var admin = new AdminUser(
                    AdminUserId.newId(), bootstrapUsername, passwordEncoder.encode(bootstrapPassword));
            adminUserRepository.saveAdminUser(admin);
        }
    }
}
