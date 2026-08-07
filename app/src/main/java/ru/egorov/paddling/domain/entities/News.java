package ru.egorov.paddling.domain.entities;

import java.time.Instant;
import java.util.UUID;
import ru.egorov.paddling.domain.Entity;
import ru.egorov.paddling.domain.exceptions.EmptyValueException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;

public final class News extends Entity<UUID> {

    private final String title;
    private final Url url;
    private final UUID sourceId;
    private final NewsCategory category;
    private final Instant publishedAt;
    private final String summary;
    private final Url imageUrl;
    private final Instant fetchedAt;
    private boolean published;

    private News(
            UUID id,
            String title,
            Url url,
            UUID sourceId,
            NewsCategory category,
            Instant publishedAt,
            String summary,
            Url imageUrl,
            Instant fetchedAt,
            boolean published) {
        super(id);
        if (title == null || title.isBlank()) {
            throw new EmptyValueException("title");
        }
        this.title = title;
        this.url = url;
        this.sourceId = sourceId;
        this.category = category;
        this.publishedAt = publishedAt;
        this.summary = summary == null ? "" : summary;
        this.imageUrl = imageUrl;
        this.fetchedAt = fetchedAt;
        this.published = published;
    }

    public static News create(
            String title,
            Url url,
            UUID sourceId,
            NewsCategory category,
            Instant publishedAt,
            String summary,
            Url imageUrl) {
        return new News(
                UUID.randomUUID(), title, url, sourceId, category, publishedAt, summary, imageUrl,
                Instant.now(), false);
    }

    public static News reconstruct(
            UUID id,
            String title,
            Url url,
            UUID sourceId,
            NewsCategory category,
            Instant publishedAt,
            String summary,
            Url imageUrl,
            Instant fetchedAt,
            boolean published) {
        return new News(id, title, url, sourceId, category, publishedAt, summary, imageUrl, fetchedAt, published);
    }

    public void publish() {
        this.published = true;
    }

    public void unpublish() {
        this.published = false;
    }

    public String getTitle() {
        return title;
    }

    public Url getUrl() {
        return url;
    }

    public UUID getSourceId() {
        return sourceId;
    }

    public NewsCategory getCategory() {
        return category;
    }

    public Instant getPublishedAt() {
        return publishedAt;
    }

    public String getSummary() {
        return summary;
    }

    public Url getImageUrl() {
        return imageUrl;
    }

    public Instant getFetchedAt() {
        return fetchedAt;
    }

    public boolean isPublished() {
        return published;
    }
}
