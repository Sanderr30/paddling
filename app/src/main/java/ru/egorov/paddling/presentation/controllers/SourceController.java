package ru.egorov.paddling.presentation.controllers;

import jakarta.validation.Valid;
import java.util.List;
import java.util.UUID;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import ru.egorov.paddling.application.services.SourceService;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.SourceId;
import ru.egorov.paddling.presentation.dto.request.source.SourceCreateRequest;
import ru.egorov.paddling.presentation.dto.request.source.SourceUpdateRequest;
import ru.egorov.paddling.presentation.dto.response.source.SourceResponse;
import ru.egorov.paddling.presentation.mappers.SourceWebMapper;

// GET (список активных) — публичный, им пользуется parser/ (Python),
// чтобы узнать, что и куда парсить, и какой sourceId подставлять при
// POST /api/news. Все остальные эндпоинты — управление источниками,
// защищены X-Api-Key (см. SecurityConfig), тот же общий секрет, что и
// у /api/news. Явного DELETE нет и не планируется: news.source_id имеет
// ON DELETE RESTRICT, реальное удаление почти всегда упёрлось бы в
// привязанные новости — практический аналог удаления это
// deactivate (см. ниже), он и есть единственный способ "убрать"
// источник.
@RestController
@RequestMapping("/api/sources")
@RequiredArgsConstructor
public class SourceController {

    private final SourceService sourceService;
    private final SourceWebMapper sourceWebMapper;

    @GetMapping
    public ResponseEntity<List<SourceResponse>> listActive() {
        return ResponseEntity.ok(sourceWebMapper.toResponseList(sourceService.listActiveSources()));
    }

    // Для админ-панели — и активные, и деактивированные. Защищено —
    // единственный защищённый GET здесь, как /api/news/all для новостей.
    @GetMapping("/all")
    public ResponseEntity<List<SourceResponse>> listAll() {
        return ResponseEntity.ok(sourceWebMapper.toResponseList(sourceService.listAllSources()));
    }

    @PostMapping
    public ResponseEntity<SourceResponse> create(@Valid @RequestBody SourceCreateRequest request) {
        var source = sourceService.createSource(
                request.name(), new Slug(request.slug()), new Url(request.baseUrl()));
        return ResponseEntity.status(HttpStatus.CREATED).body(sourceWebMapper.toResponse(source));
    }

    @PutMapping("/{sourceId}")
    public ResponseEntity<SourceResponse> update(
            @PathVariable UUID sourceId, @Valid @RequestBody SourceUpdateRequest request) {
        var source = sourceService.updateSource(
                new SourceId(sourceId), request.name(), new Url(request.baseUrl()));
        return ResponseEntity.ok(sourceWebMapper.toResponse(source));
    }

    @PostMapping("/{sourceId}/activate")
    public ResponseEntity<SourceResponse> activate(@PathVariable UUID sourceId) {
        return ResponseEntity.ok(sourceWebMapper.toResponse(sourceService.activateSource(new SourceId(sourceId))));
    }

    @PostMapping("/{sourceId}/deactivate")
    public ResponseEntity<SourceResponse> deactivate(@PathVariable UUID sourceId) {
        return ResponseEntity.ok(sourceWebMapper.toResponse(sourceService.deactivateSource(new SourceId(sourceId))));
    }
}
