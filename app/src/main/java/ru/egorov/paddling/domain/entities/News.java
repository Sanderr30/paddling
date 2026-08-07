package ru.egorov.paddling.domain.entities;

import jakarta.persistence.AttributeOverride;
import jakarta.persistence.Column;
import jakarta.persistence.Embedded;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.Entity;
import jakarta.persistence.Table;
import java.time.Instant;
import lombok.Getter;
import lombok.Setter;
import org.hibernate.annotations.JdbcTypeCode;
import org.hibernate.type.SqlTypes;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.model.NewsCategory;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.NewsId;
import ru.egorov.paddling.domain.model.id.SourceId;

@Entity
@Table(name = "news")
@Getter
@Setter
public class News extends ru.egorov.paddling.domain.Entity {

    @Column(nullable = false)
    private String title;

    @Embedded
    @AttributeOverride(name = "value", column = @Column(name = "url", nullable = false, unique = true))
    private Url url;

    // Только id источника (не Source целиком через @ManyToOne) — намеренно,
    // чтобы не словить N+1, как Car.carModel в car dealership без
    // @Fetch(FetchMode.JOIN)/@EntityGraph. Конвертируется SourceIdConverter'ом.
    @Column(name = "source_id", nullable = false)
    private SourceId sourceId;

    // Postgres-колонка category — нативный enum-тип (news_category), не
    // VARCHAR. @JdbcTypeCode(SqlTypes.NAMED_ENUM) чинит биндинг типа
    // (иначе "column is of type news_category but expression is of type
    // character varying"). Значения в самом Postgres-типе теперь верхним
    // регистром (COMPETITIONS, GEAR, ...), совпадают с Enum.name() —
    // конвертер (autoApply) с ними ломал Hibernate (NPE в EnumHelper),
    // без него @Enumerated(STRING) работает штатно.
    @Enumerated(EnumType.STRING)
    @JdbcTypeCode(SqlTypes.NAMED_ENUM)
    @Column(nullable = false)
    private NewsCategory category;

    @Column(name = "published_at", nullable = false)
    private Instant publishedAt;

    @Column(nullable = false)
    private String summary;

    @Embedded
    @AttributeOverride(name = "value", column = @Column(name = "image_url"))
    private Url imageUrl;

    @Column(name = "fetched_at", nullable = false)
    private Instant fetchedAt;

    @Column(name = "is_published", nullable = false)
    private boolean published;

    protected News() {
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
        if (title == null || title.isBlank()) {
            throw new DomainValidationException("Поле 'title' не может быть пустым");
        }
        setId(newsId.idValue());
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
