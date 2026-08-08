package ru.egorov.paddling.infrastructure.security;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpMethod;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.annotation.web.configuration.EnableWebSecurity;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.security.web.authentication.UsernamePasswordAuthenticationFilter;

@Configuration
@EnableWebSecurity
public class SecurityConfig {

    @Bean
    public SecurityFilterChain securityFilterChain(
            HttpSecurity http, ApiKeyAuthFilter apiKeyAuthFilter, ApiKeyAuthEntryPoint apiKeyAuthEntryPoint)
            throws Exception {
        http
                // REST API с ключом в заголовке, не cookie/сессия — CSRF-токен
                // тут не про что защищаться, а STATELESS убирает лишнюю
                // JSESSIONID-куку, которую иначе завёл бы Spring Security.
                .csrf(csrf -> csrf.disable())
                .sessionManagement(session -> session.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
                .authorizeHttpRequests(auth -> auth
                        // Защищённые GET — для админ-панели (видят скрытые
                        // новости/неактивные источники тоже). Правила ДО общего
                        // permitAll ниже — Spring Security берёт первое
                        // совпадение по порядку объявления, более специфичное
                        // должно идти раньше общего.
                        .requestMatchers(HttpMethod.GET, "/api/news/all", "/api/sources/all")
                        .authenticated()
                        // Новостной сайт — читать может кто угодно, без ключа.
                        .requestMatchers(HttpMethod.GET, "/api/**")
                        .permitAll()
                        // Собранный React-фронтенд (app/src/main/resources/static/).
                        // /admin — тоже просто отдаёт index.html (см. SpaController),
                        // сама проверка ключа происходит на клиенте через
                        // GET /api/news/all — эту HTML-оболочку незачем прятать.
                        .requestMatchers("/", "/index.html", "/assets/**", "/admin")
                        .permitAll()
                        // Несуществующий статический файл (404) Spring Boot форвардит
                        // на /error внутренним dispatch — без этой строчки такой
                        // forward сам попадал под anyRequest().authenticated() и
                        // отдавал 401 вместо честного 404.
                        .requestMatchers("/error")
                        .permitAll()
                        // Всё остальное под /api/** — POST /api/news (ingest),
                        // publish/unpublish — требует X-Api-Key.
                        .anyRequest()
                        .authenticated())
                // Ни Basic, ni form-login — единственный способ аутентификации
                // здесь ApiKeyAuthFilter, подключённый ниже.
                .httpBasic(basic -> basic.disable())
                .formLogin(form -> form.disable())
                .exceptionHandling(exceptions -> exceptions
                        .authenticationEntryPoint(apiKeyAuthEntryPoint)
                        .accessDeniedHandler(apiKeyAuthEntryPoint))
                .addFilterBefore(apiKeyAuthFilter, UsernamePasswordAuthenticationFilter.class);
        return http.build();
    }
}
