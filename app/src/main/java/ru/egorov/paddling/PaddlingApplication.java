package ru.egorov.paddling;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.boot.security.autoconfigure.UserDetailsServiceAutoConfiguration;

// UserDetailsServiceAutoConfiguration исключён: аутентификация здесь
// целиком через ApiKeyAuthFilter (общий секрет в заголовке), не через
// Spring Security User/UserDetailsService — без исключения Boot всё
// равно заводит дефолтного in-memory пользователя с рандомным паролем
// "на всякий случай" и шумит им в логе при каждом старте, хотя
// httpBasic/formLogin отключены и им никто не пользуется.
@SpringBootApplication(exclude = UserDetailsServiceAutoConfiguration.class)
public class PaddlingApplication {

    public static void main(String[] args) {
        SpringApplication.run(PaddlingApplication.class, args);
    }
}
