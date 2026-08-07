package ru.egorov.paddling.application.usecases;

import java.util.UUID;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.exceptions.NewsNotFoundException;

public class UnpublishNewsUseCase {

    private final NewsRepository newsRepository;

    public UnpublishNewsUseCase(NewsRepository newsRepository) {
        this.newsRepository = newsRepository;
    }

    public News execute(UUID newsId) {
        News news = newsRepository.getById(newsId).orElseThrow(() -> new NewsNotFoundException(newsId));
        news.unpublish();
        newsRepository.update(news);
        return news;
    }
}
