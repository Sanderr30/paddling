package ru.egorov.paddling.domain.entities;

import java.time.Instant;
import java.util.UUID;
import ru.egorov.paddling.domain.Entity;
import ru.egorov.paddling.domain.exceptions.EmptyValueException;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;

public final class Source extends Entity<UUID> {

    private final String name;
    private final Slug slug;
    private final Url baseUrl;
    private boolean active;
    private final Instant createdAt;

    private Source(UUID id, String name, Slug slug, Url baseUrl, boolean active, Instant createdAt) {
        super(id);
        if (name == null || name.isBlank()) {
            throw new EmptyValueException("name");
        }
        this.name = name;
        this.slug = slug;
        this.baseUrl = baseUrl;
        this.active = active;
        this.createdAt = createdAt;
    }

    public static Source create(String name, Slug slug, Url baseUrl) {
        return new Source(UUID.randomUUID(), name, slug, baseUrl, true, Instant.now());
    }

    public static Source reconstruct(
            UUID id, String name, Slug slug, Url baseUrl, boolean active, Instant createdAt) {
        return new Source(id, name, slug, baseUrl, active, createdAt);
    }

    public void activate() {
        this.active = true;
    }

    public void deactivate() {
        this.active = false;
    }

    public String getName() {
        return name;
    }

    public Slug getSlug() {
        return slug;
    }

    public Url getBaseUrl() {
        return baseUrl;
    }

    public boolean isActive() {
        return active;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }
}
