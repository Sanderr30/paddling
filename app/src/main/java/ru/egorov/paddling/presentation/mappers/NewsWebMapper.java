package ru.egorov.paddling.presentation.mappers;

import java.util.List;
import org.mapstruct.Mapper;
import org.mapstruct.Mapping;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.presentation.dto.response.news.NewsResponse;

@Mapper(componentModel = "spring")
public interface NewsWebMapper {

    @Mapping(target = "id", source = "newsId.idValue")
    @Mapping(target = "url", source = "url.value")
    @Mapping(target = "category", source = "category.value")
    @Mapping(target = "imageUrl", source = "imageUrl.value")
    NewsResponse toResponse(News news);

    List<NewsResponse> toResponseList(List<News> newsList);
}
