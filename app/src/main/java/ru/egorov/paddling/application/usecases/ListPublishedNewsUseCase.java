package ru.egorov.paddling.application.usecases;

import java.util.List;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;

public class ListPublishedNewsUseCase {

    private final NewsRepository newsRepository;

    public ListPublishedNewsUseCase(NewsRepository newsRepository) {
        this.newsRepository = newsRepository;
    }

    public List<News> execute(NewsCategory category, int limit, int offset) {
        return newsRepository.listPublished(category, limit, offset);
    }
}
