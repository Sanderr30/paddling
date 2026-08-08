package ru.egorov.paddling.infrastructure.persistence.adapters;

import java.util.Optional;
import org.springframework.stereotype.Component;
import ru.egorov.paddling.application.abstractions.AdminUserRepository;
import ru.egorov.paddling.domain.entities.AdminUser;
import ru.egorov.paddling.infrastructure.persistence.repositories.AdminUserJpaRepository;

@Component
public class AdminUserRepositoryAdapter implements AdminUserRepository {

    private final AdminUserJpaRepository jpaRepository;

    public AdminUserRepositoryAdapter(AdminUserJpaRepository jpaRepository) {
        this.jpaRepository = jpaRepository;
    }

    @Override
    public void saveAdminUser(AdminUser adminUser) {
        jpaRepository.save(adminUser);
    }

    @Override
    public Optional<AdminUser> findByUsername(String username) {
        return jpaRepository.findByUsername(username);
    }
}
