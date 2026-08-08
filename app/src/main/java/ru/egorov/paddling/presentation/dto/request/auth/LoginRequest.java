package ru.egorov.paddling.presentation.dto.request.auth;

import jakarta.validation.constraints.NotBlank;

public record LoginRequest(
        @NotBlank(message = "Поле 'username' не может быть пустым") String username,
        @NotBlank(message = "Поле 'password' не может быть пустым") String password) {
}
