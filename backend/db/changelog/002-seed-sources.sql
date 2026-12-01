--liquibase formatted sql

-- Те же 2 источника, что были засеяны в Python/Alembic-эпоху (тот же id —
-- на живой dev-БД это позволяет сохранить существующие news.source_id
-- без переливки).

--changeset sanderr30:007-seed-source-skitalets
INSERT INTO sources (id, name, slug, base_url, is_active, created_at, updated_at)
VALUES (
    '4b875f12-3628-4f86-a135-34b0b96e3c41',
    'Скиталец — водный туризм',
    'skitalets-vodnyy-turizm',
    'https://skitalets.ru/tourism-types/vodnyy-turizm/',
    TRUE, now(), now()
);
--rollback DELETE FROM sources WHERE id = '4b875f12-3628-4f86-a135-34b0b96e3c41';

--changeset sanderr30:008-seed-source-rusraftfed
INSERT INTO sources (id, name, slug, base_url, is_active, created_at, updated_at)
VALUES (
    '0ec4f1ae-e80e-40c1-b932-d31da9a83df7',
    'Федерация рафтинга России',
    'rusraftfed',
    'http://rusraftfed.ru/category/novosti-raftinga/',
    TRUE, now(), now()
);
--rollback DELETE FROM sources WHERE id = '0ec4f1ae-e80e-40c1-b932-d31da9a83df7';
