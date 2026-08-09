package ru.egorov.paddling.application.services;

import java.io.IOException;
import java.net.URI;
import java.net.URISyntaxException;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import org.springframework.stereotype.Service;
import ru.egorov.paddling.application.abstractions.SourceRepository;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.exceptions.shared.EntityNotFoundException;

// Прокси для картинок из новостей. Источник (например rusraftfed.ru) не
// обязан поддерживать HTTPS — сайт сам теперь на HTTPS (см. deploy/), и
// браузер апгрейдит/блокирует http-ресурсы на https-странице (mixed
// content); апгрейд на источник без HTTPS проваливается — картинки не
// грузятся. Бэкенд не подчиняется браузерным mixed-content-правилам,
// поэтому сам сходит за картинкой тем протоколом, что реально есть у
// источника, и отдаёт её фронту уже через наш HTTPS.
//
// НЕ открытый прокси на произвольные URL (SSRF) — разрешены только
// хосты, совпадающие с baseUrl зарегистрированных источников. Проверка
// идёт по ВСЕМ источникам (findAll, не findActive) — у уже
// деактивированного источника могут остаться старые опубликованные
// новости, их картинки не должны визуально ломаться из-за деактивации.
@Service
public class ImageProxyService {

    private static final Duration TIMEOUT = Duration.ofSeconds(10);

    private final SourceRepository sourceRepository;
    private final HttpClient httpClient;

    public ImageProxyService(SourceRepository sourceRepository) {
        this.sourceRepository = sourceRepository;
        this.httpClient = HttpClient.newBuilder()
                .connectTimeout(TIMEOUT)
                // Не следуем редиректам — источник не должен иметь
                // возможность перенаправить наш прокси куда-то ещё.
                .followRedirects(HttpClient.Redirect.NEVER)
                .build();
    }

    public FetchedImage fetch(String rawUrl) {
        URI uri = authorize(rawUrl);
        HttpRequest request = HttpRequest.newBuilder(uri).timeout(TIMEOUT).GET().build();
        HttpResponse<byte[]> response;
        try {
            response = httpClient.send(request, HttpResponse.BodyHandlers.ofByteArray());
        } catch (IOException | InterruptedException e) {
            throw new EntityNotFoundException("Не удалось получить картинку по адресу '" + rawUrl + "'");
        }
        if (response.statusCode() / 100 != 2) {
            throw new EntityNotFoundException(
                    "Источник картинки ответил " + response.statusCode() + " на '" + rawUrl + "'");
        }
        String contentType = response.headers().firstValue("Content-Type").orElse("application/octet-stream");
        if (!contentType.startsWith("image/")) {
            throw new DomainValidationException("URL не является картинкой (Content-Type: " + contentType + ")");
        }
        return new FetchedImage(response.body(), contentType);
    }

    // package-private — тестируется напрямую, без реального HTTP-запроса.
    URI authorize(String rawUrl) {
        URI uri;
        try {
            uri = new URI(rawUrl);
        } catch (URISyntaxException | NullPointerException e) {
            throw new DomainValidationException("Невалидный URL картинки: '" + rawUrl + "'");
        }
        String scheme = uri.getScheme();
        String host = uri.getHost();
        if (host == null || !("http".equals(scheme) || "https".equals(scheme))) {
            throw new DomainValidationException("Невалидный URL картинки: '" + rawUrl + "'");
        }
        boolean knownHost = sourceRepository.findAll().stream()
                .anyMatch(source -> host.equalsIgnoreCase(hostOf(source.getBaseUrl().value())));
        if (!knownHost) {
            throw new DomainValidationException("URL картинки не относится к известному источнику: '" + host + "'");
        }
        return uri;
    }

    private static String hostOf(String url) {
        try {
            return new URI(url).getHost();
        } catch (URISyntaxException e) {
            return null;
        }
    }

    public record FetchedImage(byte[] bytes, String contentType) {
    }
}
