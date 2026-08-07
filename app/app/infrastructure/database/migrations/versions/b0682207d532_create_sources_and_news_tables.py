"""create sources and news tables

Revision ID: b0682207d532
Revises:
Create Date: 2026-08-05 16:28:14.260839
"""
from alembic import op
import sqlalchemy as sa


revision = 'b0682207d532'
down_revision = None
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.execute("""
        CREATE TABLE sources (
            id UUID PRIMARY KEY,
            name VARCHAR NOT NULL,
            slug VARCHAR NOT NULL UNIQUE,
            base_url VARCHAR NOT NULL UNIQUE,
            is_active BOOLEAN NOT NULL DEFAULT TRUE,
            created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
            updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
        )
    """)
    op.execute("CREATE INDEX ix_sources_is_active ON sources (is_active)")

    op.execute("""
        CREATE TYPE news_category AS ENUM (
            'competitions', 'gear', 'water_levels', 'routes', 'general'
        )
    """)

    op.execute("""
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
        )
    """)
    op.execute(
        "CREATE INDEX ix_news_is_published_published_at ON news (is_published, published_at)"
    )
    op.execute("CREATE INDEX ix_news_category ON news (category)")


def downgrade() -> None:
    op.execute("DROP TABLE news")
    op.execute("DROP TYPE news_category")
    op.execute("DROP TABLE sources")
