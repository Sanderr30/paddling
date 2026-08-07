package ru.egorov.paddling.domain.entities;

import java.time.Instant;
import lombok.Getter;
import lombok.Setter;
import ru.egorov.paddling.domain.Entity;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;

@Getter
@Setter
public class News extends Entity {

    private String title;
    private Url url;
    // Только id источника (не Source целиком через @ManyToOne) — намеренно,
    // чтобы не словить N+1, как Car.carModel в car dealership без
    // @Fetch(FetchMode.JOIN)/@EntityGraph.
    private SourceId sourceId;
    private NewsCategory category;
    private Instant publishedAt;
    private String summary;
    private Url imageUrl;
    private Instant fetchedAt;
    private boolean published;

    protected News() {
        super(null);
    }

    public News(
            NewsId newsId,
            String title,
            Url url,
            SourceId sourceId,
            NewsCategory category,
            Instant publishedAt,
            String summary,
            Url imageUrl) {
        super(newsId.idValue());
        if (title == null || title.isBlank()) {
            throw new DomainValidationException("Поле 'title' не может быть пустым");
        }
        this.title = title;
        this.url = url;
        this.sourceId = sourceId;
        this.category = category;
        this.publishedAt = publishedAt;
        this.summary = summary == null ? "" : summary;
        this.imageUrl = imageUrl;
        this.fetchedAt = Instant.now();
        this.published = false;
    }

    public NewsId getNewsId() {
        return new NewsId(getId());
    }

    public void publish() {
        this.published = true;
    }

    public void unpublish() {
        this.published = false;
    }
}
