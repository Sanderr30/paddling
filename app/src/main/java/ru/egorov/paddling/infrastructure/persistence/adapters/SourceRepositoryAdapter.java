package ru.egorov.paddling.infrastructure.persistence.adapters;

import java.util.List;
import java.util.Optional;
import org.springframework.stereotype.Component;
import ru.egorov.paddling.application.abstractions.SourceRepository;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.id.SourceId;
import ru.egorov.paddling.infrastructure.persistence.repositories.SourceJpaRepository;

@Component
public class SourceRepositoryAdapter implements SourceRepository {

    private final SourceJpaRepository jpaRepository;

    public SourceRepositoryAdapter(SourceJpaRepository jpaRepository) {
        this.jpaRepository = jpaRepository;
    }

    @Override
    public void saveSource(Source source) {
        jpaRepository.save(source);
    }

    @Override
    public Optional<Source> findById(SourceId sourceId) {
        return jpaRepository.findById(sourceId.idValue());
    }

    @Override
    public Optional<Source> findBySlug(Slug slug) {
        return jpaRepository.findBySlug(slug);
    }

    @Override
    public List<Source> findActive() {
        return jpaRepository.findByActiveTrue();
    }

    @Override
    public List<Source> findAll() {
        // JpaRepository.findAll() уже даёт то, что нужно — своего
        // derived query заводить незачем, в отличие от findByActiveTrue.
        return jpaRepository.findAll();
    }
}
