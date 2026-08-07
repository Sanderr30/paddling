package ru.egorov.paddling.presentation.mappers;

import java.util.List;
import org.mapstruct.Mapper;
import org.mapstruct.Mapping;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.presentation.dto.response.source.SourceResponse;

@Mapper(componentModel = "spring")
public interface SourceWebMapper {

    @Mapping(target = "id", source = "sourceId.idValue")
    @Mapping(target = "slug", source = "slug.value")
    @Mapping(target = "baseUrl", source = "baseUrl.value")
    SourceResponse toResponse(Source source);

    List<SourceResponse> toResponseList(List<Source> sources);
}
