package ru.egorov.paddling.application.services;

import java.util.List;
import org.springframework.stereotype.Service;
import ru.egorov.paddling.application.abstractions.SourceRepository;
import ru.egorov.paddling.domain.entities.Source;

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
}
