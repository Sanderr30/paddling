package ru.egorov.paddling.application.abstractions;

import java.util.List;
import ru.egorov.paddling.application.dto.RawNewsItem;

public interface NewsSource {

    List<RawNewsItem> fetchLatest();
}
