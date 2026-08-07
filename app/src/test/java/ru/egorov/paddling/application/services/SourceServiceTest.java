package ru.egorov.paddling.application.services;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.SourceId;

class SourceServiceTest {

    @Test
    void listsOnlyActiveSources() {
        var repo = new FakeSourceRepository();
        var service = new SourceService(repo);

        var active = new Source(SourceId.newId(), "Активный", new Slug("active-source"),
                new Url("https://rafting.ru"));
        var inactive = new Source(SourceId.newId(), "Неактивный", new Slug("inactive-source"),
                new Url("https://old.rafting.ru"));
        inactive.deactivate();
        repo.saveSource(active);
        repo.saveSource(inactive);

        List<Source> result = service.listActiveSources();

        assertEquals(List.of(active.getSourceId()), result.stream().map(Source::getSourceId).toList());
        assertTrue(result.get(0).isActive());
    }

    @Test
    void returnsEmptyListWhenNoActiveSources() {
        var repo = new FakeSourceRepository();
        var service = new SourceService(repo);

        assertEquals(List.of(), service.listActiveSources());
    }
}
