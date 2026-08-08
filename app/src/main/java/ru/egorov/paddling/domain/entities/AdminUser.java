package ru.egorov.paddling.domain.entities;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.Table;
import java.time.Instant;
import lombok.Getter;
import lombok.Setter;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.model.id.AdminUserId;

// Единственная роль — "админ", ни ролей, ни регистрации нет и не
// планируется (см. app/README.md): один аккаунт заводится сам при
// первом старте (AdminUserBootstrap), больше через API не создаётся.
// passwordHash — bcrypt (PasswordEncoder из Spring Security), сюда
// никогда не попадает исходный пароль.
@Entity
@Table(name = "admin_users")
@Getter
@Setter
public class AdminUser extends ru.egorov.paddling.domain.Entity {

    @Column(nullable = false, unique = true)
    private String username;

    @Column(name = "password_hash", nullable = false)
    private String passwordHash;

    @Column(name = "created_at", nullable = false)
    private Instant createdAt;

    protected AdminUser() {
    }

    public AdminUser(AdminUserId adminUserId, String username, String passwordHash) {
        if (username == null || username.isBlank()) {
            throw new DomainValidationException("Поле 'username' не может быть пустым");
        }
        if (passwordHash == null || passwordHash.isBlank()) {
            throw new DomainValidationException("passwordHash не может быть пустым");
        }
        setId(adminUserId.idValue());
        this.username = username;
        this.passwordHash = passwordHash;
        this.createdAt = Instant.now();
    }

    public AdminUserId getAdminUserId() {
        return new AdminUserId(getId());
    }
}
