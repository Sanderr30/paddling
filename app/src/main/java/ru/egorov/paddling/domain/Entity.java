package ru.egorov.paddling.domain;

import jakarta.persistence.Column;
import jakarta.persistence.Id;
import jakarta.persistence.MappedSuperclass;
import jakarta.persistence.PostLoad;
import jakarta.persistence.PostPersist;
import jakarta.persistence.Transient;
import java.time.Instant;
import java.util.Objects;
import java.util.UUID;
import lombok.Getter;
import lombok.Setter;
import org.hibernate.annotations.UpdateTimestamp;
import org.springframework.data.domain.Persistable;

@MappedSuperclass
@Getter
@Setter
public abstract class Entity implements Persistable<UUID> {

    @Id
    protected UUID id;

    // sources.updated_at и news.updated_at — общее для обеих таблиц поле,
    // поэтому здесь, а не в News/Source по отдельности. "created_at" не
    // общий: у Source это createdAt, у News — свой fetchedAt (другой смысл),
    // так что в базовый класс не выносим.
    @UpdateTimestamp
    @Column(name = "updated_at")
    private Instant updatedAt;

    @Transient
    private boolean newEntity = true;

    @Override
    public boolean isNew() {
        return newEntity;
    }

    @PostLoad
    @PostPersist
    void markNotNew() {
        this.newEntity = false;
    }

    // Сознательное отличие от BaseEntity в car dealership (там equals/hashCode
    // не переопределены): равенство по id защищает от классической JPA-ловушки
    // с detached-сущностями в HashSet/Map-ключах.
    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (other == null || getClass() != other.getClass()) {
            return false;
        }
        return Objects.equals(id, ((Entity) other).id);
    }

    @Override
    public int hashCode() {
        return Objects.hashCode(id);
    }
}
