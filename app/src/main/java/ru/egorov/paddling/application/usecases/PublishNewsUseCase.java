package ru.egorov.paddling.application.usecases;

import java.util.UUID;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.exceptions.NewsNotFoundException;

public class PublishNewsUseCase {

    private final NewsRepository newsRepository;

    public PublishNewsUseCase(NewsRepository newsRepository) {
        this.newsRepository = newsRepository;
    }

    public News execute(UUID newsId) {
        News news = newsRepository.getById(newsId).orElseThrow(() -> new NewsNotFoundException(newsId));
        news.publish();
        newsRepository.update(news);
        return news;
    }
}
