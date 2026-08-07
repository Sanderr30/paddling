package ru.egorov.paddling.presentation.controllers;

import java.util.List;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import ru.egorov.paddling.application.services.SourceService;
import ru.egorov.paddling.presentation.dto.response.source.SourceResponse;
import ru.egorov.paddling.presentation.mappers.SourceWebMapper;

// Только для чтения и только активные источники — этим эндпоинтом
// пользуется parser/ (Python), чтобы узнать, что и куда парсить, и какой
// sourceId подставлять при POST /api/news. Полноценного CRUD для
// источников пока нет — заводятся через Liquibase-миграции
// (db/changelog/002-seed-sources.sql), не через API.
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
}
