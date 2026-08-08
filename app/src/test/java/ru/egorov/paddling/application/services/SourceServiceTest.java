package ru.egorov.paddling.application.services;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;
import java.util.Set;
import org.junit.jupiter.api.Nested;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.exceptions.shared.EntityNotFoundException;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.SourceId;

class SourceServiceTest {

    @Nested
    class ListActiveSources {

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

    @Nested
    class ListAllSources {

        @Test
        void includesInactiveUnlikeListActiveSources() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);

            var active = service.createSource("Активный", new Slug("active-source"), new Url("https://rafting.ru"));
            var inactive = service.createSource(
                    "Неактивный", new Slug("inactive-source"), new Url("https://old.rafting.ru"));
            service.deactivateSource(inactive.getSourceId());

            List<Source> all = service.listAllSources();
            List<Source> onlyActive = service.listActiveSources();

            assertEquals(2, all.size());
            assertEquals(1, onlyActive.size());
            assertEquals(
                    Set.of(active.getSourceId(), inactive.getSourceId()),
                    all.stream().map(Source::getSourceId).collect(java.util.stream.Collectors.toSet()));
        }
    }

    @Nested
    class CreateSource {

        @Test
        void createsNewActiveSource() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);

            var source = service.createSource("Новый источник", new Slug("new-source"), new Url("https://new.ru"));

            assertTrue(source.isActive());
            assertEquals("Новый источник", source.getName());
            assertTrue(repo.findById(source.getSourceId()).isPresent());
        }

        @Test
        void throwsOnDuplicateSlug() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);
            service.createSource("Первый", new Slug("dup-slug"), new Url("https://first.ru"));

            assertThrows(DomainValidationException.class,
                    () -> service.createSource("Второй", new Slug("dup-slug"), new Url("https://second.ru")));
        }
    }

    @Nested
    class UpdateSource {

        @Test
        void updatesNameAndBaseUrl() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);
            var source = service.createSource("Старое имя", new Slug("some-source"), new Url("https://old.ru"));

            var updated = service.updateSource(source.getSourceId(), "Новое имя", new Url("https://new.ru"));

            assertEquals("Новое имя", updated.getName());
            assertEquals(new Url("https://new.ru"), updated.getBaseUrl());
            assertEquals("Новое имя", repo.findById(source.getSourceId()).orElseThrow().getName());
        }

        @Test
        void throwsWhenSourceNotFound() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);

            assertThrows(EntityNotFoundException.class,
                    () -> service.updateSource(SourceId.newId(), "Имя", new Url("https://rafting.ru")));
        }

        @Test
        void throwsWhenNameBlank() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);
            var source = service.createSource("Имя", new Slug("some-source"), new Url("https://rafting.ru"));

            assertThrows(DomainValidationException.class,
                    () -> service.updateSource(source.getSourceId(), "  ", new Url("https://rafting.ru")));
        }
    }

    @Nested
    class ActivateDeactivate {

        @Test
        void deactivateThenActivateRoundTrip() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);
            var source = service.createSource("Источник", new Slug("some-source"), new Url("https://rafting.ru"));

            var deactivated = service.deactivateSource(source.getSourceId());
            assertFalse(deactivated.isActive());

            var activated = service.activateSource(source.getSourceId());
            assertTrue(activated.isActive());
        }

        @Test
        void throwsWhenSourceNotFound() {
            var repo = new FakeSourceRepository();
            var service = new SourceService(repo);

            assertThrows(EntityNotFoundException.class, () -> service.deactivateSource(SourceId.newId()));
            assertThrows(EntityNotFoundException.class, () -> service.activateSource(SourceId.newId()));
        }
    }
}
