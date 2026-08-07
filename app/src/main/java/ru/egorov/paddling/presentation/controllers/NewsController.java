package ru.egorov.paddling.presentation.controllers;

import java.util.List;
import java.util.UUID;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import ru.egorov.paddling.application.services.NewsService;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.presentation.dto.response.news.NewsResponse;
import ru.egorov.paddling.presentation.mappers.NewsWebMapper;

@RestController
@RequestMapping("/api/news")
@RequiredArgsConstructor
public class NewsController {

    private final NewsService newsService;
    private final NewsWebMapper newsWebMapper;

    @GetMapping
    public ResponseEntity<List<NewsResponse>> listPublished(
            @RequestParam(required = false) NewsCategory category,
            @RequestParam(defaultValue = "20") int limit,
            @RequestParam(defaultValue = "0") int offset) {
        return ResponseEntity.ok(
                newsWebMapper.toResponseList(newsService.listPublishedNews(category, limit, offset)));
    }

    @PostMapping("/{newsId}/publish")
    public ResponseEntity<NewsResponse> publish(@PathVariable UUID newsId) {
        return ResponseEntity.ok(newsWebMapper.toResponse(newsService.publishNews(new NewsId(newsId))));
    }

    @PostMapping("/{newsId}/unpublish")
    public ResponseEntity<NewsResponse> unpublish(@PathVariable UUID newsId) {
        return ResponseEntity.ok(newsWebMapper.toResponse(newsService.unpublishNews(new NewsId(newsId))));
    }
}
