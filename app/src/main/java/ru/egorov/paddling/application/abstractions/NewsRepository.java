package ru.egorov.paddling.application.abstractions;

import java.util.List;
import java.util.Optional;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;

public interface NewsRepository {

    void saveNews(News news);

    Optional<News> findById(NewsId newsId);

    Optional<News> findByUrl(Url url);

    List<News> findPublished(NewsCategory category, int limit, int offset);

    // Для админ-панели: и опубликованные, и скрытые — иначе снятую с
    // публикации новость неоткуда будет найти и вернуть обратно.
    List<News> findAllNews(NewsCategory category, int limit, int offset);
}
