package ru.egorov.paddling.domain.entities;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.time.Instant;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.exceptions.EmptyValueException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

class NewsTest {

    private News makeNews(String title) {
        return News.create(
                title,
                new Url("https://rafting.ru/news/1"),
                UUID.randomUUID(),
                NewsCategory.ROUTES,
                Instant.now(),
                null,
                null);
    }

    @Test
    void createdUnpublishedByDefault() {
        assertFalse(makeNews("Открылся сплав по реке Белая").isPublished());
    }

    @Test
    void publishUnpublish() {
        var news = makeNews("Открылся сплав по реке Белая");
        news.publish();
        assertTrue(news.isPublished());
        news.unpublish();
        assertFalse(news.isPublished());
    }

    @Test
    void rejectsEmptyTitle() {
        assertThrows(EmptyValueException.class, () -> makeNews("   "));
    }

    @Test
    void optionalFieldsHaveSaneDefaults() {
        var news = makeNews("Открылся сплав по реке Белая");
        assertEquals("", news.getSummary());
        assertNull(news.getImageUrl());
    }
}
