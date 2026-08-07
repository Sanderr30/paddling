package ru.egorov.paddling.application.abstractions;

import java.util.List;
import java.util.Optional;
import java.util.UUID;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.Slug;

public interface SourceRepository {

    void add(Source source);

    void update(Source source);

    Optional<Source> getById(UUID sourceId);

    Optional<Source> getBySlug(Slug slug);

    List<Source> listActive();
}
