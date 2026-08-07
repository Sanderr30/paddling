package ru.egorov.paddling.domain;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;

import java.time.Instant;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;

class EntityEqualityTest {

    @Test
    void equalByIdEvenIfFieldsDiffer() {
        UUID sharedId = UUID.randomUUID();
        var first = News.reconstruct(
                sharedId, "Заголовок 1", new Url("https://rafting.ru/1"), UUID.randomUUID(),
                NewsCategory.GENERAL, Instant.now(), "", null, Instant.now(), false);
        var second = News.reconstruct(
                sharedId, "Совсем другой заголовок", new Url("https://rafting.ru/2"), UUID.randomUUID(),
                NewsCategory.GEAR, Instant.now(), "", null, Instant.now(), true);

        assertEquals(first, second);
        assertEquals(first.hashCode(), second.hashCode());
    }

    @Test
    void notEqualWithDifferentId() {
        var first = News.create("A", new Url("https://rafting.ru/1"), UUID.randomUUID(),
                NewsCategory.GENERAL, Instant.now(), null, null);
        var second = News.create("B", new Url("https://rafting.ru/2"), UUID.randomUUID(),
                NewsCategory.GENERAL, Instant.now(), null, null);

        assertNotEquals(first, second);
    }

    @Test
    void notEqualAcrossEntityTypes() {
        UUID sharedId = UUID.randomUUID();
        var news = News.reconstruct(
                sharedId, "A", new Url("https://rafting.ru/1"), UUID.randomUUID(),
                NewsCategory.GENERAL, Instant.now(), "", null, Instant.now(), false);
        var source = Source.reconstruct(
                sharedId, "Source", new Slug("rafting-ru"), new Url("https://rafting.ru"), true, Instant.now());

        assertNotEquals(news, source);
    }
}
