package ru.egorov.paddling.presentation.dto.response.news;

import java.time.Instant;
import java.util.UUID;
import lombok.Data;

@Data
public class NewsResponse {
    private UUID id;
    private String title;
    private String url;
    private String category;
    private Instant publishedAt;
    private String summary;
    private String imageUrl;
    private boolean published;
}
