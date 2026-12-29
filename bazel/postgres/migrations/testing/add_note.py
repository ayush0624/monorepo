"""Add a nullable field without discarding existing records."""

from alembic import op
import sqlalchemy as sa

revision = "002"
down_revision = "001"


def upgrade() -> None:
    op.add_column("records", sa.Column("note", sa.Text()))


def downgrade() -> None:
    op.drop_column("records", "note")
