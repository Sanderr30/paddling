package ru.egorov.paddling.infrastructure.persistence.repositories;

import java.util.List;
import java.util.Optional;
import java.util.UUID;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import ru.egorov.paddling.domain.entities.Source;
import ru.egorov.paddling.domain.model.Slug;

@Repository
public interface SourceJpaRepository extends JpaRepository<Source, UUID> {

    Optional<Source> findBySlug(Slug slug);

    List<Source> findByActiveTrue();
}
