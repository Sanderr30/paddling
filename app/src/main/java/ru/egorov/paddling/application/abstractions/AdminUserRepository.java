package ru.egorov.paddling.application.abstractions;

import java.util.Optional;
import ru.egorov.paddling.domain.entities.AdminUser;

public interface AdminUserRepository {

    void saveAdminUser(AdminUser adminUser);

    Optional<AdminUser> findByUsername(String username);
}
