"""seed source rusraftfed

Revision ID: a7c79f322f87
Revises: 5262a8d7195c
Create Date: 2026-08-07 14:15:37.991734
"""
from alembic import op
import sqlalchemy as sa


# revision identifiers, used by Alembic.
revision = 'a7c79f322f87'
down_revision = '5262a8d7195c'
branch_labels = None
depends_on = None

SOURCE_ID = "0ec4f1ae-e80e-40c1-b932-d31da9a83df7"


def upgrade() -> None:
    op.execute(f"""
        INSERT INTO sources (id, name, slug, base_url, is_active, created_at, updated_at)
        VALUES (
            '{SOURCE_ID}',
            'Федерация рафтинга России',
            'rusraftfed',
            'http://rusraftfed.ru/category/novosti-raftinga/',
            TRUE,
            now(),
            now()
        )
    """)


def downgrade() -> None:
    op.execute(f"DELETE FROM sources WHERE id = '{SOURCE_ID}'")
