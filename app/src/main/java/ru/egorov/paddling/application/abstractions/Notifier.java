package ru.egorov.paddling.application.abstractions;

import ru.egorov.paddling.domain.entities.News;

public interface Notifier {

    void notifyNewNews(News news);
}
