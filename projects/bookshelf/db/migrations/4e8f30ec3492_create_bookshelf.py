"""Create the bookshelf table."""

import sqlalchemy as sa
from alembic import op

revision = "4e8f30ec3492"
down_revision = None


def upgrade() -> None:
    op.create_table(
        "bookshelf",
        sa.Column("id", sa.Integer(), nullable=False),
        sa.Column("name", sa.String(), nullable=False),
        sa.Column("author", sa.String(), nullable=False),
        sa.PrimaryKeyConstraint("id"),
    )


def downgrade() -> None:
    op.drop_table("bookshelf")
