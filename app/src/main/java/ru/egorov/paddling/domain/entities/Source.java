package ru.egorov.paddling.domain.entities;

import jakarta.persistence.AttributeOverride;
import jakarta.persistence.Column;
import jakarta.persistence.Embedded;
import jakarta.persistence.Entity;
import jakarta.persistence.Table;
import java.time.Instant;
import lombok.Getter;
import lombok.Setter;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.SourceId;

@Entity
@Table(name = "sources")
@Getter
@Setter
public class Source extends ru.egorov.paddling.domain.Entity {

    @Column(nullable = false)
    private String name;

    @Embedded
    @AttributeOverride(name = "value", column = @Column(name = "slug", nullable = false, unique = true))
    private Slug slug;

    @Embedded
    @AttributeOverride(name = "value", column = @Column(name = "base_url", nullable = false, unique = true))
    private Url baseUrl;

    @Column(name = "is_active", nullable = false)
    private boolean active;

    @Column(name = "created_at", nullable = false)
    private Instant createdAt;

    protected Source() {
    }

    public Source(SourceId sourceId, String name, Slug slug, Url baseUrl) {
        if (name == null || name.isBlank()) {
            throw new DomainValidationException("Поле 'name' не может быть пустым");
        }
        setId(sourceId.idValue());
        this.name = name;
        this.slug = slug;
        this.baseUrl = baseUrl;
        this.active = true;
        this.createdAt = Instant.now();
    }

    public SourceId getSourceId() {
        return new SourceId(getId());
    }

    public void activate() {
        this.active = true;
    }

    public void deactivate() {
        this.active = false;
    }
}
