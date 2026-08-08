package ru.egorov.paddling.application.services;

import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import ru.egorov.paddling.application.abstractions.SourceRepository;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.id.SourceId;

class FakeSourceRepository implements SourceRepository {

    private final Map<SourceId, Source> byId = new HashMap<>();

    @Override
    public void saveSource(Source source) {
        byId.put(source.getSourceId(), source);
    }

    @Override
    public Optional<Source> findById(SourceId sourceId) {
        return Optional.ofNullable(byId.get(sourceId));
    }

    @Override
    public Optional<Source> findBySlug(Slug slug) {
        return byId.values().stream().filter(s -> s.getSlug().equals(slug)).findFirst();
    }

    @Override
    public List<Source> findActive() {
        return byId.values().stream().filter(Source::isActive).toList();
    }

    @Override
    public List<Source> findAll() {
        return List.copyOf(byId.values());
    }
}
