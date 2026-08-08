package ru.egorov.paddling.presentation.dto.response.source;

import java.util.UUID;
import lombok.Data;

@Data
public class SourceResponse {
    private UUID id;
    private String name;
    private String slug;
    private String baseUrl;
    private boolean active;
}
