--liquibase formatted sql

--changeset sanderr30:001-create-sources-table
CREATE TABLE sources (
    id UUID PRIMARY KEY,
    name VARCHAR NOT NULL,
    slug VARCHAR NOT NULL UNIQUE,
    base_url VARCHAR NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
--rollback DROP TABLE sources;

--changeset sanderr30:002-index-sources-is-active
CREATE INDEX ix_sources_is_active ON sources (is_active);
--rollback DROP INDEX ix_sources_is_active;

--changeset sanderr30:003-create-news-category-enum
-- Значения сразу верхним регистром (COMPETITIONS, ...), совпадают с
-- Java Enum.name(). В Python/Alembic-эпоху были строчными и позже
-- переименованы вручную из-за конфликта Hibernate с нативным Postgres
-- enum'ом (детали — app/README.md). Тут переигрывать эту историю смысла
-- нет: это новый источник правды по схеме, сразу создаём как нужно Java.
CREATE TYPE news_category AS ENUM (
    'COMPETITIONS', 'GEAR', 'WATER_LEVELS', 'ROUTES', 'GENERAL'
);
--rollback DROP TYPE news_category;

--changeset sanderr30:004-create-news-table
CREATE TABLE news (
    id UUID PRIMARY KEY,
    title VARCHAR NOT NULL,
    url VARCHAR NOT NULL UNIQUE,
    source_id UUID NOT NULL REFERENCES sources(id) ON DELETE RESTRICT,
    category news_category NOT NULL,
    published_at TIMESTAMPTZ NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    image_url VARCHAR,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    is_published BOOLEAN NOT NULL DEFAULT FALSE
);
--rollback DROP TABLE news;

--changeset sanderr30:005-index-news-published
CREATE INDEX ix_news_is_published_published_at ON news (is_published, published_at);
--rollback DROP INDEX ix_news_is_published_published_at;

--changeset sanderr30:006-index-news-category
CREATE INDEX ix_news_category ON news (category);
--rollback DROP INDEX ix_news_category;
