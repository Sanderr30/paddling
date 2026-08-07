package ru.egorov.paddling.domain.exceptions;

import java.util.UUID;

public class NewsNotFoundException extends DomainException {

    private final UUID newsId;

    public NewsNotFoundException(UUID newsId) {
        super("Новость " + newsId + " не найдена");
        this.newsId = newsId;
    }

    public UUID getNewsId() {
        return newsId;
    }
}
