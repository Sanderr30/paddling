"""seed initial source skitalets

Revision ID: 5262a8d7195c
Revises: b0682207d532
Create Date: 2026-08-05 18:34:50.329382
"""
from alembic import op
import sqlalchemy as sa


# revision identifiers, used by Alembic.
revision = '5262a8d7195c'
down_revision = 'b0682207d532'
branch_labels = None
depends_on = None

SOURCE_ID = "4b875f12-3628-4f86-a135-34b0b96e3c41"


def upgrade() -> None:
    op.execute(f"""
        INSERT INTO sources (id, name, slug, base_url, is_active, created_at, updated_at)
        VALUES (
            '{SOURCE_ID}',
            'Скиталец — водный туризм',
            'skitalets-vodnyy-turizm',
            'https://skitalets.ru/tourism-types/vodnyy-turizm/',
            TRUE,
            now(),
            now()
        )
    """)


def downgrade() -> None:
    op.execute(f"DELETE FROM sources WHERE id = '{SOURCE_ID}'")
