package ru.egorov.paddling.domain.model.id;

import jakarta.persistence.AttributeConverter;
import jakarta.persistence.Converter;
import java.util.UUID;

// Хранит SourceId как обычный UUID-столбец (news.source_id) — без
// @ManyToOne на Source, намеренно (см. News.sourceId), чтобы Hibernate
// не тянул за собой Source целиком и не создавал риск N+1.
@Converter(autoApply = true)
public class SourceIdConverter implements AttributeConverter<SourceId, UUID> {

    @Override
    public UUID convertToDatabaseColumn(SourceId attribute) {
        return attribute == null ? null : attribute.idValue();
    }

    @Override
    public SourceId convertToEntityAttribute(UUID dbData) {
        return dbData == null ? null : new SourceId(dbData);
    }
}
