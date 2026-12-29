"""Initial revision for the packaged history fixture."""

from alembic import op
import sqlalchemy as sa

revision = "001"
down_revision = None


def upgrade() -> None:
    op.create_table("records", sa.Column("id", sa.Integer, primary_key=True))


def downgrade() -> None:
    op.drop_table("records")
