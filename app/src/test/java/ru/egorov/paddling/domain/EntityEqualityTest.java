package ru.egorov.paddling.domain;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;

import java.time.Instant;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;

class EntityEqualityTest {

    @Test
    void equalByIdEvenIfFieldsDiffer() {
        NewsId sharedId = NewsId.newId();
        var first = new News(sharedId, "Заголовок 1", new Url("https://rafting.ru/1"), SourceId.newId(),
                NewsCategory.GENERAL, Instant.now(), "", null);
        var second = new News(sharedId, "Совсем другой заголовок", new Url("https://rafting.ru/2"), SourceId.newId(),
                NewsCategory.GEAR, Instant.now(), "", null);

        assertEquals(first, second);
        assertEquals(first.hashCode(), second.hashCode());
    }

    @Test
    void notEqualWithDifferentId() {
        var first = new News(NewsId.newId(), "A", new Url("https://rafting.ru/1"), SourceId.newId(),
                NewsCategory.GENERAL, Instant.now(), null, null);
        var second = new News(NewsId.newId(), "B", new Url("https://rafting.ru/2"), SourceId.newId(),
                NewsCategory.GENERAL, Instant.now(), null, null);

        assertNotEquals(first, second);
    }

    @Test
    void notEqualAcrossEntityTypes() {
        NewsId sharedId = NewsId.newId();
        var news = new News(sharedId, "A", new Url("https://rafting.ru/1"), SourceId.newId(),
                NewsCategory.GENERAL, Instant.now(), "", null);
        var source = new Source(new SourceId(sharedId.idValue()), "Source", new Slug("rafting-ru"),
                new Url("https://rafting.ru"));

        assertNotEquals(news, source);
    }
}
