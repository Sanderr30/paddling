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
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.exceptions.shared.EntityNotFoundException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;

class NewsServiceTest {

    private RawNewsItem rawItem(String url) {
        return new RawNewsItem("Заголовок", new Url(url), NewsCategory.ROUTES, Instant.now(), "", null);
    }

    // saveParsedNews теперь проверяет, что sourceId реально существует —
    // без регистрации в FakeSourceRepository любой прежде "случайный"
    // SourceId.newId() в тестах ниже стал бы EntityNotFoundException.
    private SourceId registerSource(FakeSourceRepository sourceRepo) {
        var source = new Source(SourceId.newId(), "Источник", new Slug("source"), new Url("https://rafting.ru"));
        sourceRepo.saveSource(source);
        return source.getSourceId();
    }

    @Nested
    class SaveParsedNews {

        @Test
        void savesNewNewsAutoPublished() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var sourceId = registerSource(sourceRepo);

            var news = service.saveParsedNews(rawItem("https://rafting.ru/news/1"), sourceId);

            assertTrue(repo.findById(news.getNewsId()).isPresent());
            assertEquals(sourceId, news.getSourceId());
            assertTrue(news.isPublished()); // MVP: без модерации, публикуется сразу
        }

        @Test
        void deduplicatesByUrl() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var sourceId = registerSource(sourceRepo);
            var item = rawItem("https://rafting.ru/news/1");

            var first = service.saveParsedNews(item, sourceId);
            var second = service.saveParsedNews(item, sourceId);

            assertEquals(first.getNewsId(), second.getNewsId());
            assertEquals(1, repo.findPublished(null, 20, 0).size());
        }

        @Test
        void throwsWhenSourceDoesNotExist() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);

            assertThrows(EntityNotFoundException.class,
                    () -> service.saveParsedNews(rawItem("https://rafting.ru/news/1"), SourceId.newId()));
            assertTrue(repo.findByUrl(new Url("https://rafting.ru/news/1")).isEmpty()); // не сохранилось
        }

        @Test
        void deduplicationByUrlWinsBeforeSourceCheck() {
            // Дедуп по url — раньше проверки sourceId: если новость с этим
            // url уже есть, saveParsedNews просто возвращает её, даже если
            // переданный (например, ошибочный) sourceId не существует —
            // повторный вызов ничего не создаёт заново, значит и source не
            // проверяется на этом пути.
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var sourceId = registerSource(sourceRepo);
            var item = rawItem("https://rafting.ru/news/1");
            var first = service.saveParsedNews(item, sourceId);

            var second = service.saveParsedNews(item, SourceId.newId()); // несуществующий sourceId

            assertEquals(first.getNewsId(), second.getNewsId());
        }
    }

    @Nested
    class PublishUnpublish {

        @Test
        void publishMarksNewsAsPublished() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), registerSource(sourceRepo));
            service.unpublishNews(news.getNewsId()); // сначала скрыли

            var published = service.publishNews(news.getNewsId());

            assertTrue(published.isPublished());
            assertTrue(repo.findById(news.getNewsId()).orElseThrow().isPublished());
        }

        @Test
        void unpublishMarksNewsAsUnpublished() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), registerSource(sourceRepo));

            var unpublished = service.unpublishNews(news.getNewsId());

            assertFalse(unpublished.isPublished());
        }

        @Test
        void publishThrowsWhenNewsNotFound() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);

            assertThrows(EntityNotFoundException.class, () -> service.publishNews(NewsId.newId()));
        }
    }

    @Nested
    class UpdateNews {

        @Test
        void updatesTitleCategorySummaryAndImageUrl() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), registerSource(sourceRepo));

            var updated = service.updateNews(
                    news.getNewsId(), "Новый заголовок", NewsCategory.GEAR, "Новое саммари",
                    new Url("https://rafting.ru/image.jpg"));

            assertEquals("Новый заголовок", updated.getTitle());
            assertEquals(NewsCategory.GEAR, updated.getCategory());
            assertEquals("Новое саммари", updated.getSummary());
            assertEquals(new Url("https://rafting.ru/image.jpg"), updated.getImageUrl());
            assertEquals("Новый заголовок", repo.findById(news.getNewsId()).orElseThrow().getTitle());
        }

        @Test
        void nullSummaryBecomesEmptyString() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), registerSource(sourceRepo));

            var updated = service.updateNews(news.getNewsId(), "Заголовок", NewsCategory.GEAR, null, null);

            assertEquals("", updated.getSummary());
        }

        @Test
        void throwsWhenNewsNotFound() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);

            assertThrows(EntityNotFoundException.class,
                    () -> service.updateNews(NewsId.newId(), "Заголовок", NewsCategory.GEAR, "", null));
        }

        @Test
        void throwsWhenTitleBlank() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), registerSource(sourceRepo));

            assertThrows(DomainValidationException.class,
                    () -> service.updateNews(news.getNewsId(), "  ", NewsCategory.GEAR, "", null));
        }

        @Test
        void throwsWhenCategoryNull() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var news = service.saveParsedNews(rawItem("https://rafting.ru/1"), registerSource(sourceRepo));

            assertThrows(DomainValidationException.class,
                    () -> service.updateNews(news.getNewsId(), "Заголовок", null, "", null));
        }
    }

    @Nested
    class ListPublishedNews {

        @Test
        void listsOnlyPublishedOrderedByNewestFirst() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var sourceId = registerSource(sourceRepo);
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
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var sourceId = registerSource(sourceRepo);

            var gearNews = service.saveParsedNews(new RawNewsItem("Снаряжение", new Url("https://rafting.ru/gear"),
                    NewsCategory.GEAR, Instant.now(), "", null), sourceId);
            service.saveParsedNews(new RawNewsItem("Маршрут", new Url("https://rafting.ru/routes"),
                    NewsCategory.ROUTES, Instant.now(), "", null), sourceId);

            List<News> result = service.listPublishedNews(NewsCategory.GEAR, 20, 0);

            assertEquals(List.of(gearNews.getNewsId()), result.stream().map(News::getNewsId).toList());
        }
    }

    @Nested
    class ListAllNews {

        @Test
        void includesUnpublishedUnlikeListPublishedNews() {
            var repo = new FakeNewsRepository();
            var sourceRepo = new FakeSourceRepository();
            var service = new NewsService(repo, sourceRepo);
            var sourceId = registerSource(sourceRepo);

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
