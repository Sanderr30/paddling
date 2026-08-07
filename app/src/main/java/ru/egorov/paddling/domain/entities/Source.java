package ru.egorov.paddling.domain.entities;

import java.time.Instant;
import lombok.Getter;
import lombok.Setter;
import ru.egorov.paddling.domain.Entity;
import ru.egorov.paddling.domain.exceptions.shared.DomainValidationException;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.domain.model.id.SourceId;

@Getter
@Setter
public class Source extends Entity {

    private String name;
    private Slug slug;
    private Url baseUrl;
    private boolean active;
    private Instant createdAt;

    protected Source() {
        super(null);
    }

    public Source(SourceId sourceId, String name, Slug slug, Url baseUrl) {
        super(sourceId.idValue());
        if (name == null || name.isBlank()) {
            throw new DomainValidationException("Поле 'name' не может быть пустым");
        }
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
