package ru.egorov.paddling.presentation.controllers;

import java.time.Duration;
import org.springframework.http.CacheControl;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import ru.egorov.paddling.application.services.ImageProxyService;

// Публичный GET — отдельного правила в SecurityConfig не понадобилось,
// уже покрывается общим GET /api/** permitAll.
@RestController
@RequestMapping("/api/images")
public class ImageProxyController {

    private final ImageProxyService imageProxyService;

    public ImageProxyController(ImageProxyService imageProxyService) {
        this.imageProxyService = imageProxyService;
    }

    @GetMapping("/proxy")
    public ResponseEntity<byte[]> proxy(@RequestParam String url) {
        ImageProxyService.FetchedImage fetched = imageProxyService.fetch(url);
        return ResponseEntity.ok()
                .contentType(MediaType.parseMediaType(fetched.contentType()))
                .cacheControl(CacheControl.maxAge(Duration.ofHours(24)).cachePublic())
                .body(fetched.bytes());
    }
}
