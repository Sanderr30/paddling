package ru.egorov.paddling.domain.model.id;

import java.util.UUID;

public record AdminUserId(UUID idValue) {

    public static AdminUserId newId() {
        return new AdminUserId(UUID.randomUUID());
    }
}
