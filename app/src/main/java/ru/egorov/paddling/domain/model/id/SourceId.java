package ru.egorov.paddling.domain.model.id;

import java.util.UUID;

public record SourceId(UUID idValue) {

    public static SourceId newId() {
        return new SourceId(UUID.randomUUID());
    }
}
