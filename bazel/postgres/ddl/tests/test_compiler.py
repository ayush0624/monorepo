import unittest
from contextlib import closing

import psycopg2
import sqlalchemy as sa
from sqlalchemy.dialects import postgresql

from bazel.postgres.ddl.compiler import render
from common.python.postgres.testing.loader import postgres_database


class CompilerTest(unittest.TestCase):
    def test_script_preserves_postgres_types_defaults_and_dependencies(self) -> None:
        metadata = sa.MetaData()
        sa.Table(
            "items",
            metadata,
            sa.Column("owner", sa.ForeignKey("owners.id"), nullable=False),
            sa.Column(
                "state", sa.Enum("new", "done", name="state"), server_default="new"
            ),
            sa.Column("label", sa.Text, server_default="50%"),
            sa.Index("state_idx", "state"),
            sa.Index("owner_idx", "owner"),
        )
        sa.Table("owners", metadata, sa.Column("id", sa.Integer, primary_key=True))
        script = render(metadata, postgresql.dialect(paramstyle="named"))
        self.assertLess(
            script.index("CREATE INDEX owner_idx"),
            script.index("CREATE INDEX state_idx"),
        )
        url = self.enterContext(postgres_database())
        with closing(psycopg2.connect(url)) as conn, conn.cursor() as cursor:
            cursor.execute(script)
            cursor.execute("INSERT INTO owners DEFAULT VALUES")
            cursor.execute(
                "INSERT INTO items (owner) VALUES (1) RETURNING state, label"
            )
            self.assertEqual(cursor.fetchone(), ("new", "50%"))
            with self.assertRaises(psycopg2.errors.ForeignKeyViolation):
                cursor.execute("INSERT INTO items (owner) VALUES (2)")
