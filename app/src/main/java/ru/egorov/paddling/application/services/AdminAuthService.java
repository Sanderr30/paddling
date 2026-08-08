package ru.egorov.paddling.application.services;

import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import ru.egorov.paddling.application.abstractions.AdminUserRepository;
import ru.egorov.paddling.domain.entities.AdminUser;
import ru.egorov.paddling.domain.exceptions.shared.AuthenticationFailedException;
import ru.egorov.paddling.infrastructure.security.JwtService;

// Единственное место в application/, где напрямую используется класс из
// infrastructure/ (JwtService) — сознательное отступление от строгого
// направления зависимостей "внутрь". Выпуск/проверка JWT — не доменная
// операция, которую стоило бы прятать за отдельным портом ради одного
// вызывающего; тот же уровень прагматизма, что и решение "домен = JPA
// Entity" в этом проекте (см. app/README.md, "Вариант А").
@Service
public class AdminAuthService {

    private final AdminUserRepository adminUserRepository;
    private final PasswordEncoder passwordEncoder;
    private final JwtService jwtService;

    public AdminAuthService(
            AdminUserRepository adminUserRepository, PasswordEncoder passwordEncoder, JwtService jwtService) {
        this.adminUserRepository = adminUserRepository;
        this.passwordEncoder = passwordEncoder;
        this.jwtService = jwtService;
    }

    public String login(String username, String password) {
        return adminUserRepository.findByUsername(username)
                .filter(candidate -> passwordEncoder.matches(password, candidate.getPasswordHash()))
                .map(AdminUser::getUsername)
                .map(jwtService::issueToken)
                // Одно сообщение на оба случая ("нет такого username" и
                // "пароль не совпал") — не подсказываем, что именно не так,
                // иначе по ответу можно перебором узнавать существующие
                // username'ы.
                .orElseThrow(() -> new AuthenticationFailedException("Неверный логин или пароль"));
    }
}
