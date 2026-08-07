package ru.egorov.paddling;

import static org.assertj.core.api.Assertions.assertThat;

import java.time.Instant;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.transaction.annotation.Transactional;
import ru.egorov.paddling.application.abstractions.NewsRepository;
import ru.egorov.paddling.application.abstractions.SourceRepository;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;

// Намеренно НЕ Testcontainers (хотя зависимость в build.gradle уже есть на
// будущее) — идёт на уже поднятый docker-compose Postgres из
// application.yml, у которого реальная схема ещё с Python/Alembic-эпохи.
// spring.jpa.hibernate.ddl-auto=validate уже сам по себе проверяет, что
// JPA-маппинг совпадает со схемой — если контекст поднимется, маппинг верный.
@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.NONE)
@Transactional // откатываем изменения после теста — общая БД, не одноразовый контейнер
class PersistenceIntegrationTest {

    @Autowired
    private SourceRepository sourceRepository;

    @Autowired
    private NewsRepository newsRepository;

    @Test
    void savesAndFindsSourceAndNews() {
        var source = new Source(
                SourceId.newId(), "Rafting.ru (integration test)", new Slug("rafting-ru-itest"),
                new Url("https://rafting.ru/itest"));
        sourceRepository.saveSource(source);

        var news = new News(
                NewsId.newId(),
                "Интеграционный тест: сплав по реке Белая",
                new Url("https://rafting.ru/itest/news/1"),
                source.getSourceId(),
                NewsCategory.ROUTES,
                Instant.now(),
                "",
                null);
        news.publish();
        newsRepository.saveNews(news);

        var foundSource = sourceRepository.findById(source.getSourceId());
        assertThat(foundSource).isPresent();
        assertThat(foundSource.get().getName()).isEqualTo("Rafting.ru (integration test)");

        var foundByUrl = newsRepository.findByUrl(news.getUrl());
        assertThat(foundByUrl).isPresent();
        assertThat(foundByUrl.get().getNewsId()).isEqualTo(news.getNewsId());
        assertThat(foundByUrl.get().isPublished()).isTrue();

        var published = newsRepository.findPublished(NewsCategory.ROUTES, 50, 0);
        assertThat(published).extracting(News::getNewsId).contains(news.getNewsId());
    }
}
