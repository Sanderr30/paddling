package ru.egorov.paddling.infrastructure.persistence.repositories;

import java.util.List;
import java.util.Optional;
import java.util.UUID;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

@Repository
public interface NewsJpaRepository extends JpaRepository<News, UUID> {

    Optional<News> findByUrl(Url url);

    List<News> findByPublishedTrueAndCategoryOrderByPublishedAtDesc(NewsCategory category, Pageable pageable);

    List<News> findByPublishedTrueOrderByPublishedAtDesc(Pageable pageable);

    // Для админ-панели — без фильтра по published, в отличие от пары выше.
    List<News> findByCategoryOrderByPublishedAtDesc(NewsCategory category, Pageable pageable);

    List<News> findAllByOrderByPublishedAtDesc(Pageable pageable);
}
