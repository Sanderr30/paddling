package ru.egorov.paddling.application.usecases;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.time.Instant;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.application.dto.RawNewsItem;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

class SaveParsedNewsUseCaseTest {

    private RawNewsItem makeRawItem(String url) {
        return new RawNewsItem(
                "Открылся сплав по реке Белая",
                new Url(url),
                NewsCategory.ROUTES,
                Instant.now(),
                "",
                null);
    }

    @Test
    void savesNewNewsAutoPublished() {
        var repo = new FakeNewsRepository();
        var useCase = new SaveParsedNewsUseCase(repo);
        var sourceId = UUID.randomUUID();

        var news = useCase.execute(makeRawItem("https://rafting.ru/news/1"), sourceId);

        assertTrue(repo.getById(news.getId()).isPresent());
        assertEquals(sourceId, news.getSourceId());
        assertTrue(news.isPublished()); // MVP: без модерации, публикуется сразу
    }

    @Test
    void deduplicatesByUrl() {
        var repo = new FakeNewsRepository();
        var useCase = new SaveParsedNewsUseCase(repo);
        var sourceId = UUID.randomUUID();
        var rawItem = makeRawItem("https://rafting.ru/news/1");

        var first = useCase.execute(rawItem, sourceId);
        var second = useCase.execute(rawItem, sourceId);

        assertEquals(first.getId(), second.getId());
        assertEquals(1, repo.listPublished(null, 20, 0).size());
    }
}
