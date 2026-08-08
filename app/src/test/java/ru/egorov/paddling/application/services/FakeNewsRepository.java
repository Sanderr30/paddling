package ru.egorov.paddling.application.services;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;

class FakeNewsRepository implements NewsRepository {

    private final Map<NewsId, News> byId = new HashMap<>();

    @Override
    public void saveNews(News news) {
        byId.put(news.getNewsId(), news);
    }

    @Override
    public Optional<News> findById(NewsId newsId) {
        return Optional.ofNullable(byId.get(newsId));
    }

    @Override
    public Optional<News> findByUrl(Url url) {
        return byId.values().stream().filter(n -> n.getUrl().equals(url)).findFirst();
    }

    @Override
    public List<News> findPublished(NewsCategory category, int limit, int offset) {
        return byId.values().stream()
                .filter(News::isPublished)
                .filter(n -> category == null || n.getCategory() == category)
                .sorted(Comparator.comparing(News::getPublishedAt).reversed())
                .skip(offset)
                .limit(limit)
                .collect(java.util.stream.Collectors.toCollection(ArrayList::new));
    }

    @Override
    public List<News> findAllNews(NewsCategory category, int limit, int offset) {
        return byId.values().stream()
                .filter(n -> category == null || n.getCategory() == category)
                .sorted(Comparator.comparing(News::getPublishedAt).reversed())
                .skip(offset)
                .limit(limit)
                .collect(java.util.stream.Collectors.toCollection(ArrayList::new));
    }
}
