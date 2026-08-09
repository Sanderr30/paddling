package ru.egorov.paddling.application.services;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import java.net.URI;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.SourceId;

// Тестирует только authorize() — package-private, без реального
// HTTP-запроса (сам fetch() проверен вживую curl'ом через живой
// эндпоинт, не юнит-тестом, тот же подход, что и у parser/-интеграции).
class ImageProxyServiceTest {

    private final FakeSourceRepository sourceRepository = new FakeSourceRepository();
    private final ImageProxyService service = new ImageProxyService(sourceRepository);

    private void registerSource(String baseUrl) {
        sourceRepository.saveSource(
                new Source(SourceId.newId(), "Источник", new Slug("source-" + baseUrl.hashCode()), new Url(baseUrl)));
    }

    @Test
    void authorizesUrlMatchingKnownSourceHost() {
        registerSource("http://rusraftfed.ru");

        URI result = service.authorize("http://rusraftfed.ru/wp-content/uploads/image.png");

        assertEquals("rusraftfed.ru", result.getHost());
    }

    @Test
    void authorizesEvenWhenSchemeDiffersFromSourceBaseUrl() {
        // Источник зарегистрирован как http, а конкретная картинка может
        // быть на https того же хоста (или наоборот) — проверяем хост, не
        // схему целиком.
        registerSource("http://rusraftfed.ru");

        URI result = service.authorize("https://rusraftfed.ru/image.png");

        assertEquals("rusraftfed.ru", result.getHost());
    }

    @Test
    void rejectsUrlWithUnknownHost() {
        registerSource("http://rusraftfed.ru");

        assertThrows(
                DomainValidationException.class, () -> service.authorize("http://evil.example.com/image.png"));
    }

    @Test
    void rejectsUrlWithNoRegisteredSourcesAtAll() {
        assertThrows(
                DomainValidationException.class, () -> service.authorize("http://rusraftfed.ru/image.png"));
    }

    @Test
    void rejectsMalformedUrl() {
        registerSource("http://rusraftfed.ru");

        assertThrows(DomainValidationException.class, () -> service.authorize("not a url"));
    }

    @Test
    void rejectsNonHttpScheme() {
        registerSource("http://rusraftfed.ru");

        assertThrows(
                DomainValidationException.class, () -> service.authorize("ftp://rusraftfed.ru/image.png"));
    }
}
