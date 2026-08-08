package ru.egorov.paddling.application.services;

import java.util.HashMap;
import java.util.Map;
import java.util.Optional;
import ru.egorov.paddling.application.abstractions.AdminUserRepository;
import ru.egorov.paddling.domain.entities.AdminUser;

class FakeAdminUserRepository implements AdminUserRepository {

    private final Map<String, AdminUser> byUsername = new HashMap<>();

    @Override
    public void saveAdminUser(AdminUser adminUser) {
        byUsername.put(adminUser.getUsername(), adminUser);
    }

    @Override
    public Optional<AdminUser> findByUsername(String username) {
        return Optional.ofNullable(byUsername.get(username));
    }
}
