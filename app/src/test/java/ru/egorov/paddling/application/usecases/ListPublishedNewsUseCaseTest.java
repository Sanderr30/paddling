package ru.egorov.paddling.application.usecases;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.List;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.application.dto.RawNewsItem;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

class ListPublishedNewsUseCaseTest {

    @Test
    void listsOnlyPublishedOrderedByNewestFirst() {
        var repo = new FakeNewsRepository();
        var sourceId = UUID.randomUUID();
        var save = new SaveParsedNewsUseCase(repo);
        Instant now = Instant.now();

        var older = save.execute(new RawNewsItem("Старая", new Url("https://rafting.ru/old"),
                NewsCategory.ROUTES, now.minus(200, ChronoUnit.DAYS), "", null), sourceId);
        var newer = save.execute(new RawNewsItem("Новая", new Url("https://rafting.ru/new"),
                NewsCategory.ROUTES, now.minus(30, ChronoUnit.DAYS), "", null), sourceId);
        var hidden = save.execute(new RawNewsItem("Скрытая", new Url("https://rafting.ru/hidden"),
                NewsCategory.ROUTES, now, "", null), sourceId);
        new UnpublishNewsUseCase(repo).execute(hidden.getId()); // вручную скрытая

        List<News> result = new ListPublishedNewsUseCase(repo).execute(null, 20, 0);

        assertEquals(List.of(newer.getId(), older.getId()), result.stream().map(News::getId).toList());
    }

    @Test
    void filtersByCategory() {
        var repo = new FakeNewsRepository();
        var save = new SaveParsedNewsUseCase(repo);

        var gearNews = save.execute(new RawNewsItem("Снаряжение", new Url("https://rafting.ru/gear"),
                NewsCategory.GEAR, Instant.now(), "", null), UUID.randomUUID());
        save.execute(new RawNewsItem("Маршрут", new Url("https://rafting.ru/routes"),
                NewsCategory.ROUTES, Instant.now(), "", null), UUID.randomUUID());

        List<News> result = new ListPublishedNewsUseCase(repo).execute(NewsCategory.GEAR, 20, 0);

        assertEquals(List.of(gearNews.getId()), result.stream().map(News::getId).toList());
    }
}
