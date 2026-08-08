package ru.egorov.paddling.application.abstractions;

import java.util.List;
import java.util.Optional;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.id.SourceId;

public interface SourceRepository {

    void saveSource(Source source);

    Optional<Source> findById(SourceId sourceId);

    Optional<Source> findBySlug(Slug slug);

    List<Source> findActive();

    // Для админ-панели/API управления источниками — и активные, и
    // деактивированные, в отличие от findActive() выше.
    List<Source> findAll();
}
