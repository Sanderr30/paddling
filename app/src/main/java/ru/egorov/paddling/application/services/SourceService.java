package ru.egorov.paddling.application.services;

import java.util.List;
import org.springframework.stereotype.Service;
import ru.egorov.paddling.application.abstractions.SourceRepository;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.exceptions.shared.EntityNotFoundException;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.SourceId;

@Service
public class SourceService {

    private final SourceRepository sourceRepository;

    public SourceService(SourceRepository sourceRepository) {
        this.sourceRepository = sourceRepository;
    }

    // Нужен парсеру: узнать, какие источники сейчас активны, и получить
    // их id/baseUrl, прежде чем слать сюда же спарсенные новости через
    // NewsController.ingest().
    public List<Source> listActiveSources() {
        return sourceRepository.findActive();
    }

    // Для админки — и активные, и деактивированные.
    public List<Source> listAllSources() {
        return sourceRepository.findAll();
    }

    public Source createSource(String name, Slug slug, Url baseUrl) {
        // Postgres и так не пустит дубликат (unique-констрейнт на slug/
        // base_url), но там это будет голым 500 (DataIntegrityViolationException).
        // Проверяем заранее — та же логика, что дедуп по url в
        // NewsService.saveParsedNews, только тут это ошибка, а не тихий upsert:
        // источник заводит человек через админку, у него должна быть обратная
        // связь, а не молчаливая склейка с существующим.
        if (sourceRepository.findBySlug(slug).isPresent()) {
            throw new DomainValidationException("Источник со slug '" + slug.value() + "' уже существует");
        }
        Source source = new Source(SourceId.newId(), name, slug, baseUrl);
        sourceRepository.saveSource(source);
        return source;
    }

    public Source updateSource(SourceId sourceId, String name, Url baseUrl) {
        // Source.setName() — голый Lombok-сеттер, конструктор Source
        // проверяет непустое имя только при создании, не здесь — проверяем
        // сами, иначе апдейтом можно молча стереть имя в пустую строку.
        if (name == null || name.isBlank()) {
            throw new DomainValidationException("Поле 'name' не может быть пустым");
        }
        Source source = findSourceOrThrow(sourceId);
        source.setName(name);
        source.setBaseUrl(baseUrl);
        sourceRepository.saveSource(source);
        return source;
    }

    public Source activateSource(SourceId sourceId) {
        Source source = findSourceOrThrow(sourceId);
        source.activate();
        sourceRepository.saveSource(source);
        return source;
    }

    public Source deactivateSource(SourceId sourceId) {
        Source source = findSourceOrThrow(sourceId);
        source.deactivate();
        sourceRepository.saveSource(source);
        return source;
    }

    private Source findSourceOrThrow(SourceId sourceId) {
        return sourceRepository.findById(sourceId)
                .orElseThrow(() -> new EntityNotFoundException("Источник " + sourceId.idValue() + " не найден"));
    }
}
