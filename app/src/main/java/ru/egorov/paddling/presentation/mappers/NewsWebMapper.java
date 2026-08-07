package ru.egorov.paddling.presentation.mappers;

import java.util.List;
import org.mapstruct.Mapper;
import org.mapstruct.Mapping;
import ru.egorov.paddling.application.dto.RawNewsItem;
import ru.egorov.paddling.domain.entities.News;
import ru.egorov.paddling.domain.model.Url;
import ru.egorov.paddling.presentation.dto.request.news.NewsIngestRequest;
import ru.egorov.paddling.presentation.dto.response.news.NewsResponse;

@Mapper(componentModel = "spring")
public interface NewsWebMapper {

    @Mapping(target = "id", source = "newsId.idValue")
    @Mapping(target = "url", source = "url.value")
    @Mapping(target = "category", source = "category.value")
    @Mapping(target = "imageUrl", source = "imageUrl.value")
    NewsResponse toResponse(News news);

    List<NewsResponse> toResponseList(List<News> newsList);

    // sourceId сюда не входит: NewsService.saveParsedNews() принимает его
    // отдельным параметром, не как часть RawNewsItem.
    RawNewsItem toRawNewsItem(NewsIngestRequest request);

    // MapStruct не подхватывает канонический конструктор record'а как
    // неявную конвертацию сам — нужен явный default-метод с нужной
    // сигнатурой (Url map(String)), тогда он находится автоматически, без
    // qualifier'ов в @Mapping. null проходит насквозь — imageUrl опционален.
    default Url mapUrl(String value) {
        return value == null ? null : new Url(value);
    }
}
