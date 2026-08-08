package ru.egorov.paddling.presentation.controllers;

import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import ru.egorov.paddling.application.services.AdminAuthService;
import ru.egorov.paddling.presentation.dto.request.auth.LoginRequest;
import ru.egorov.paddling.presentation.dto.response.auth.LoginResponse;

// Единственный публичный (permitAll) POST во всём API — иначе получить
// первый JWT было бы неоткуда (курица/яйцо: чтобы залогиниться, нужен
// токен, чтобы получить токен, нужно залогиниться).
@RestController
@RequestMapping("/api/auth")
@RequiredArgsConstructor
public class AuthController {

    private final AdminAuthService adminAuthService;

    @PostMapping("/login")
    public ResponseEntity<LoginResponse> login(@Valid @RequestBody LoginRequest request) {
        String token = adminAuthService.login(request.username(), request.password());
        return ResponseEntity.ok(new LoginResponse(token));
    }
}
