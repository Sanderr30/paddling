package ru.egorov.paddling.application.services;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.List;
import java.util.Set;
import org.junit.jupiter.api.Nested;
import org.junit.jupiter.api.Test;
import ru.egorov.paddling.application.dto.RawNewsItem;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.exceptions.shared.EntityNotFoundException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;

class NewsServiceTest {

    private RawNewsItem rawItem(String url) {
        return new RawNewsItem("Заголовок", new Url(url), NewsCategory.ROUTES, Instant.now(), "", null);
    }

    @Nested
    class SaveParsedNews {

        @Test
        void savesNewNewsAutoPublished() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);
            var sourceId = SourceId.newId();

            var news = service.saveParsedNews(rawItem("https://rafting.ru/news/1"), sourceId);

            assertTrue(repo.findById(news.getNewsId()).isPresent());
            assertEquals(sourceId, news.getSourceId());
            assertTrue(news.isPublished()); // MVP: без модерации, публикуется сразу
        }

        @Test
        void deduplicatesByUrl() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);
            var sourceId = SourceId.newId();
            var item = rawItem("https://rafting.ru/news/1");

            var first = service.saveParsedNews(item, sourceId);
            var second = service.saveParsedNews(item, sourceId);

            assertEquals(first.getNewsId(), second.getNewsId());
            assertEquals(1, repo.findPublished(null, 20, 0).size());
        }
    }

    @Nested
    class PublishUnpublish {

        @Test
        void publishMarksNewsAsPublished() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), SourceId.newId());
            service.unpublishNews(news.getNewsId()); // сначала скрыли

            var published = service.publishNews(news.getNewsId());

            assertTrue(published.isPublished());
            assertTrue(repo.findById(news.getNewsId()).orElseThrow().isPublished());
        }

        @Test
        void unpublishMarksNewsAsUnpublished() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), SourceId.newId());

            var unpublished = service.unpublishNews(news.getNewsId());

            assertFalse(unpublished.isPublished());
        }

        @Test
        void publishThrowsWhenNewsNotFound() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);

            assertThrows(EntityNotFoundException.class, () -> service.publishNews(NewsId.newId()));
        }
    }

    @Nested
    class ListPublishedNews {

        @Test
        void listsOnlyPublishedOrderedByNewestFirst() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);
            var sourceId = SourceId.newId();
            Instant now = Instant.now();

            var older = service.saveParsedNews(new RawNewsItem("Старая", new Url("https://rafting.ru/old"),
                    NewsCategory.ROUTES, now.minus(200, ChronoUnit.DAYS), "", null), sourceId);
            var newer = service.saveParsedNews(new RawNewsItem("Новая", new Url("https://rafting.ru/new"),
                    NewsCategory.ROUTES, now.minus(30, ChronoUnit.DAYS), "", null), sourceId);
            var hidden = service.saveParsedNews(new RawNewsItem("Скрытая", new Url("https://rafting.ru/hidden"),
                    NewsCategory.ROUTES, now, "", null), sourceId);
            service.unpublishNews(hidden.getNewsId()); // вручную скрытая

            List<News> result = service.listPublishedNews(null, 20, 0);

            assertEquals(List.of(newer.getNewsId(), older.getNewsId()), result.stream().map(News::getNewsId).toList());
        }

        @Test
        void filtersByCategory() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);

            var gearNews = service.saveParsedNews(new RawNewsItem("Снаряжение", new Url("https://rafting.ru/gear"),
                    NewsCategory.GEAR, Instant.now(), "", null), SourceId.newId());
            service.saveParsedNews(new RawNewsItem("Маршрут", new Url("https://rafting.ru/routes"),
                    NewsCategory.ROUTES, Instant.now(), "", null), SourceId.newId());

            List<News> result = service.listPublishedNews(NewsCategory.GEAR, 20, 0);

            assertEquals(List.of(gearNews.getNewsId()), result.stream().map(News::getNewsId).toList());
        }
    }

    @Nested
    class ListAllNews {

        @Test
        void includesUnpublishedUnlikeListPublishedNews() {
            var repo = new FakeNewsRepository();
            var service = new NewsService(repo);
            var sourceId = SourceId.newId();

            var visible = service.saveParsedNews(
                    rawItem("https://rafting.ru/visible"), sourceId);
            var hidden = service.saveParsedNews(
                    rawItem("https://rafting.ru/hidden"), sourceId);
            service.unpublishNews(hidden.getNewsId());

            List<News> all = service.listAllNews(null, 20, 0);
            List<News> published = service.listPublishedNews(null, 20, 0);

            assertEquals(2, all.size()); // и видимая, и скрытая — для админки
            assertEquals(1, published.size()); // публичный список — только видимая
            assertEquals(
                    Set.of(visible.getNewsId(), hidden.getNewsId()),
                    all.stream().map(News::getNewsId).collect(java.util.stream.Collectors.toSet()));
        }
    }
}
