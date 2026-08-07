package ru.egorov.paddling.domain;

import java.util.Objects;
import java.util.UUID;

public abstract class Entity {

    protected UUID id;

    protected Entity(UUID id) {
        this.id = id;
    }

    public UUID getId() {
        return id;
    }

    protected void setId(UUID id) {
        this.id = id;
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
