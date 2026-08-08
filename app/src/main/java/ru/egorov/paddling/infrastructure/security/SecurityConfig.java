package ru.egorov.paddling.infrastructure.security;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpMethod;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.annotation.web.configuration.EnableWebSecurity;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.security.web.authentication.UsernamePasswordAuthenticationFilter;

@Configuration
@EnableWebSecurity
public class SecurityConfig {

    @Bean
    public PasswordEncoder passwordEncoder() {
        return new BCryptPasswordEncoder();
    }

    @Bean
    public SecurityFilterChain securityFilterChain(
            HttpSecurity http,
            ApiKeyAuthFilter apiKeyAuthFilter,
            JwtAuthFilter jwtAuthFilter,
            ApiKeyAuthEntryPoint apiKeyAuthEntryPoint)
            throws Exception {
        http
                // REST API с ключом/токеном в заголовке, не cookie/сессия —
                // CSRF-токен тут не про что защищаться, а STATELESS убирает
                // лишнюю JSESSIONID-куку, которую иначе завёл бы Spring Security.
                .csrf(csrf -> csrf.disable())
                .sessionManagement(session -> session.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
                .authorizeHttpRequests(auth -> auth
                        // Логин — единственный публичный POST во всём API,
                        // иначе первый токен получить неоткуда. Правило ДО
                        // общего "всё остальное — ROLE_ADMIN" ниже.
                        .requestMatchers(HttpMethod.POST, "/api/auth/login")
                        .permitAll()
                        // Ingest — только parser/ (X-Api-Key), не человек с
                        // JWT: у ApiKeyAuthFilter/JwtAuthFilter разные права
                        // (ROLE_SERVICE/ROLE_ADMIN), hasAuthority различает
                        // их не хуже, чем общий authenticated() бы слил в одно.
                        .requestMatchers(HttpMethod.POST, "/api/news")
                        .hasAuthority("ROLE_SERVICE")
                        // Защищённые GET — для админ-панели (видят скрытые
                        // новости/неактивные источники тоже). Тоже только
                        // логин, не ключ: parser/ им не пользуется. Правило
                        // ДО общего permitAll ниже — Spring Security берёт
                        // первое совпадение по порядку объявления.
                        .requestMatchers(HttpMethod.GET, "/api/news/all", "/api/sources/all")
                        .hasAuthority("ROLE_ADMIN")
                        // Новостной сайт — читать может кто угодно, без ключа.
                        .requestMatchers(HttpMethod.GET, "/api/**")
                        .permitAll()
                        // Собранный React-фронтенд (app/src/main/resources/static/).
                        // /admin — тоже просто отдаёт index.html (см. SpaController),
                        // сама проверка логина происходит на клиенте через
                        // POST /api/auth/login + GET /api/news/all — эту
                        // HTML-оболочку незачем прятать.
                        .requestMatchers("/", "/index.html", "/assets/**", "/admin")
                        .permitAll()
                        // Несуществующий статический файл (404) Spring Boot форвардит
                        // на /error внутренним dispatch — без этой строчки такой
                        // forward сам попадал под правило ниже и отдавал 401
                        // вместо честного 404.
                        .requestMatchers("/error")
                        .permitAll()
                        // Всё остальное под /api/** — publish/unpublish, CRUD
                        // источников — только залогиненный админ.
                        .anyRequest()
                        .hasAuthority("ROLE_ADMIN"))
                // Ни Basic, ни form-login — аутентификация только через
                // ApiKeyAuthFilter/JwtAuthFilter, подключённые ниже.
                .httpBasic(basic -> basic.disable())
                .formLogin(form -> form.disable())
                .exceptionHandling(exceptions -> exceptions
                        .authenticationEntryPoint(apiKeyAuthEntryPoint)
                        .accessDeniedHandler(apiKeyAuthEntryPoint))
                // Порядок между собой не важен — оба фильтра независимо
                // проверяют свой заголовок (X-Api-Key/Authorization) и
                // выставляют Authentication только при совпадении; ни один
                // не видит и не трогает работу другого.
                .addFilterBefore(apiKeyAuthFilter, UsernamePasswordAuthenticationFilter.class)
                .addFilterBefore(jwtAuthFilter, UsernamePasswordAuthenticationFilter.class);
        return http.build();
    }
}
