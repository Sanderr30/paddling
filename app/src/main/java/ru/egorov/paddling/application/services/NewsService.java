package ru.egorov.paddling.application.services;

import java.util.List;
import org.springframework.stereotype.Service;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.application.abstractions.SourceRepository;
import ru.egorov.paddling.application.dto.RawNewsItem;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.exceptions.shared.EntityNotFoundException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;

@Service
public class NewsService {

    private final NewsRepository newsRepository;
    private final SourceRepository sourceRepository;

    public NewsService(NewsRepository newsRepository, SourceRepository sourceRepository) {
        this.newsRepository = newsRepository;
        this.sourceRepository = sourceRepository;
    }

    public News saveParsedNews(RawNewsItem rawItem, SourceId sourceId) {
        var existing = newsRepository.findByUrl(rawItem.url());
        if (existing.isPresent()) {
            return existing.get();
        }

        // Bean Validation на NewsIngestRequest проверяет только, что
        // sourceId не null — не то, что он ссылается на реально
        // существующий источник. Без этой проверки битый/случайный
        // sourceId долетел бы до FK-констрейнта news.source_id и упал бы
        // сырым 500, а не понятным 404.
        if (sourceRepository.findById(sourceId).isEmpty()) {
            throw new EntityNotFoundException("Источник " + sourceId.idValue() + " не найден");
        }

        News news = new News(
                NewsId.newId(),
                rawItem.title(),
                rawItem.url(),
                sourceId,
                rawItem.category(),
                rawItem.publishedAt(),
                rawItem.summary(),
                rawItem.imageUrl());
        // MVP: без модерации — всё, что нашёл парсер, сразу видно на сайте/в API.
        news.publish();
        newsRepository.saveNews(news);
        return news;
    }

    public List<News> listPublishedNews(NewsCategory category, int limit, int offset) {
        return newsRepository.findPublished(category, limit, offset);
    }

    // Для админ-панели — и опубликованные, и скрытые. Доступ ограничен на
    // уровне presentation/ (SecurityConfig), не здесь: сервис сам по себе
    // не знает про X-Api-Key, это не его забота.
    public List<News> listAllNews(NewsCategory category, int limit, int offset) {
        return newsRepository.findAllNews(category, limit, offset);
    }

    public News publishNews(NewsId newsId) {
        News news = findNewsOrThrow(newsId);
        news.publish();
        newsRepository.saveNews(news);
        return news;
    }

    public News unpublishNews(NewsId newsId) {
        News news = findNewsOrThrow(newsId);
        news.unpublish();
        newsRepository.saveNews(news);
        return news;
    }

    private News findNewsOrThrow(NewsId newsId) {
        return newsRepository.findById(newsId)
                .orElseThrow(() -> new EntityNotFoundException("Новость " + newsId.idValue() + " не найдена"));
    }
}
