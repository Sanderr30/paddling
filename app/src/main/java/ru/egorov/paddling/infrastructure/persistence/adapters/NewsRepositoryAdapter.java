package ru.egorov.paddling.infrastructure.persistence.adapters;

import java.util.List;
import java.util.Optional;
import org.springframework.data.domain.PageRequest;
import org.springframework.stereotype.Component;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.infrastructure.persistence.repositories.NewsJpaRepository;

@Component
public class NewsRepositoryAdapter implements NewsRepository {

    private final NewsJpaRepository jpaRepository;

    public NewsRepositoryAdapter(NewsJpaRepository jpaRepository) {
        this.jpaRepository = jpaRepository;
    }

    @Override
    public void saveNews(News news) {
        jpaRepository.save(news);
    }

    @Override
    public Optional<News> findById(NewsId newsId) {
        return jpaRepository.findById(newsId.idValue());
    }

    @Override
    public Optional<News> findByUrl(Url url) {
        return jpaRepository.findByUrl(url);
    }

    @Override
    public List<News> findPublished(NewsCategory category, int limit, int offset) {
        // Смещение считаем кратным limit (постраничный вывод) — Spring Data
        // Pageable работает номерами страниц, а не произвольным offset.
        var pageable = PageRequest.of(offset / limit, limit);
        return category == null
                ? jpaRepository.findByPublishedTrueOrderByPublishedAtDesc(pageable)
                : jpaRepository.findByPublishedTrueAndCategoryOrderByPublishedAtDesc(category, pageable);
    }

    @Override
    public List<News> findAllNews(NewsCategory category, int limit, int offset) {
        var pageable = PageRequest.of(offset / limit, limit);
        return category == null
                ? jpaRepository.findAllByOrderByPublishedAtDesc(pageable)
                : jpaRepository.findByCategoryOrderByPublishedAtDesc(category, pageable);
    }
}
