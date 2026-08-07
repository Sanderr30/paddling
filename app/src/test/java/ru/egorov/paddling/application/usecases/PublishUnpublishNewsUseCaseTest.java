package ru.egorov.paddling.application.usecases;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.time.Instant;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.application.dto.RawNewsItem;
import ru.egorov.paddling.domain.exceptions.NewsNotFoundException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

class PublishUnpublishNewsUseCaseTest {

    private RawNewsItem makeRawItem(String url) {
        return new RawNewsItem("Заголовок", new Url(url), NewsCategory.ROUTES, Instant.now(), "", null);
    }

    @Test
    void publishMarksNewsAsPublished() {
        var repo = new FakeNewsRepository();
        var news = new SaveParsedNewsUseCase(repo).execute(makeRawItem("https://rafting.ru/1"), UUID.randomUUID());
        new UnpublishNewsUseCase(repo).execute(news.getId()); // сначала скрыли

        var published = new PublishNewsUseCase(repo).execute(news.getId());

        assertTrue(published.isPublished());
        assertTrue(repo.getById(news.getId()).orElseThrow().isPublished());
    }

    @Test
    void unpublishMarksNewsAsUnpublished() {
        var repo = new FakeNewsRepository();
        var news = new SaveParsedNewsUseCase(repo).execute(makeRawItem("https://rafting.ru/1"), UUID.randomUUID());

        var unpublished = new UnpublishNewsUseCase(repo).execute(news.getId());

        assertFalse(unpublished.isPublished());
    }

    @Test
    void publishThrowsWhenNewsNotFound() {
        var repo = new FakeNewsRepository();

        assertThrows(NewsNotFoundException.class, () -> new PublishNewsUseCase(repo).execute(UUID.randomUUID()));
    }
}
