--liquibase formatted sql

-- Сама строка не сидируется миграцией (в отличие от sources) — заводится
-- динамически при первом старте приложения (AdminUserBootstrap), из
-- переменных окружения ADMIN_USERNAME/ADMIN_PASSWORD, паролем в виде
-- bcrypt-хэша. Миграции доставать реальный пароль неоткуда и не надо —
-- она только создаёт таблицу.

--changeset sanderr30:010-create-admin-users-table
CREATE TABLE admin_users (
    id UUID PRIMARY KEY,
    username VARCHAR NOT NULL UNIQUE,
    password_hash VARCHAR NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
--rollback DROP TABLE admin_users;
