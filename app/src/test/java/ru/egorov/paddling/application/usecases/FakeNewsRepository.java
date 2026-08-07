package ru.egorov.paddling.application.usecases;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.UUID;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

class FakeNewsRepository implements NewsRepository {

    private final Map<UUID, News> byId = new HashMap<>();

    @Override
    public void add(News news) {
        byId.put(news.getId(), news);
    }

    @Override
    public void update(News news) {
        byId.put(news.getId(), news);
    }

    @Override
    public Optional<News> getById(UUID newsId) {
        return Optional.ofNullable(byId.get(newsId));
    }

    @Override
    public Optional<News> getByUrl(Url url) {
        return byId.values().stream().filter(n -> n.getUrl().equals(url)).findFirst();
    }

    @Override
    public List<News> listPublished(NewsCategory category, int limit, int offset) {
        return byId.values().stream()
                .filter(News::isPublished)
                .filter(n -> category == null || n.getCategory() == category)
                .sorted(Comparator.comparing(News::getPublishedAt).reversed())
                .skip(offset)
                .limit(limit)
                .collect(java.util.stream.Collectors.toCollection(ArrayList::new));
    }
}
