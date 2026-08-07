package ru.egorov.paddling.application.usecases;

import java.util.UUID;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.application.dto.RawNewsItem;
import ru.egorov.paddling.domain.entities.News;

public class SaveParsedNewsUseCase {

    private final NewsRepository newsRepository;

    public SaveParsedNewsUseCase(NewsRepository newsRepository) {
        this.newsRepository = newsRepository;
    }

    public News execute(RawNewsItem rawItem, UUID sourceId) {
        var existing = newsRepository.getByUrl(rawItem.url());
        if (existing.isPresent()) {
            return existing.get();
        }

        var news = News.create(
                rawItem.title(),
                rawItem.url(),
                sourceId,
                rawItem.category(),
                rawItem.publishedAt(),
                rawItem.summary(),
                rawItem.imageUrl());
        // MVP: без модерации — всё, что нашёл парсер, сразу видно на сайте/в API.
        news.publish();
        newsRepository.add(news);
        return news;
    }
}
