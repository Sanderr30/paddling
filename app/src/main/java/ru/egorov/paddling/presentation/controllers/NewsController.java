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
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import ru.egorov.paddling.application.services.NewsService;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;
import ru.egorov.paddling.presentation.dto.request.news.NewsIngestRequest;
import ru.egorov.paddling.presentation.dto.request.news.NewsUpdateRequest;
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

    // Для админ-панели (web/) — и опубликованные, и скрытые, иначе снятую
    // с публикации новость неоткуда будет найти и вернуть обратно.
    // Защищено X-Api-Key — см. SecurityConfig (единственный GET, требующий
    // ключ, остальные /api/** GET публичны).
    @GetMapping("/all")
    public ResponseEntity<List<NewsResponse>> listAll(
            @RequestParam(required = false) NewsCategory category,
            @RequestParam(defaultValue = "20") int limit,
            @RequestParam(defaultValue = "0") int offset) {
        return ResponseEntity.ok(newsWebMapper.toResponseList(newsService.listAllNews(category, limit, offset)));
    }

    // Сюда шлёт parser/ (Python) то, что нашёл на сайте-источнике; sourceId
    // берётся заранее из GET /api/sources. Дедуп по url и авто-публикация —
    // внутри NewsService.saveParsedNews (MVP: без модерации).
    @PostMapping
    public ResponseEntity<NewsResponse> ingest(@Valid @RequestBody NewsIngestRequest request) {
        var news = newsService.saveParsedNews(
                newsWebMapper.toRawNewsItem(request), new SourceId(request.sourceId()));
        return ResponseEntity.status(HttpStatus.CREATED).body(newsWebMapper.toResponse(news));
    }

    // Правка того, что парсер мог угадать неверно — title/category/
    // summary/imageUrl, не url/sourceId/publishedAt (см. NewsUpdateRequest).
    // PUT, не PATCH: заменяет весь этот набор полей целиком, не
    // отдельные — та же семантика, что у SourceController.update.
    @PutMapping("/{newsId}")
    public ResponseEntity<NewsResponse> update(
            @PathVariable UUID newsId, @Valid @RequestBody NewsUpdateRequest request) {
        var news = newsService.updateNews(
                new NewsId(newsId),
                request.title(),
                request.category(),
                request.summary(),
                newsWebMapper.mapUrl(request.imageUrl()));
        return ResponseEntity.ok(newsWebMapper.toResponse(news));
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
