package ru.egorov.paddling.domain.model.id;

import java.util.UUID;

public record NewsId(UUID idValue) {

    public static NewsId newId() {
        return new NewsId(UUID.randomUUID());
    }
}
