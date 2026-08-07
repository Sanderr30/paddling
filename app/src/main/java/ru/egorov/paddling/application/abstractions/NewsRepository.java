package ru.egorov.paddling.application.abstractions;

import java.util.List;
import java.util.Optional;
import java.util.UUID;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

public interface NewsRepository {

    void add(News news);

    void update(News news);

    Optional<News> getById(UUID newsId);

    Optional<News> getByUrl(Url url);

    List<News> listPublished(NewsCategory category, int limit, int offset);
}
