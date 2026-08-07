package ru.egorov.paddling.domain;

import java.util.Objects;

public abstract class Entity<ID> {

    protected final ID id;

    protected Entity(ID id) {
        this.id = id;
    }

    public ID getId() {
        return id;
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (other == null || getClass() != other.getClass()) {
            return false;
        }
        return Objects.equals(id, ((Entity<?>) other).id);
    }

    @Override
    public int hashCode() {
        return Objects.hashCode(id);
    }
}
