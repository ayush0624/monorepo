import os
import subprocess
import unittest

from common.python.postgres.testing.loader import Database
from common.python.runfiles import runfiles


class UpgradeTest(unittest.TestCase):
    def test_direct_upgrade_preserves_existing_rows_at_head(self) -> None:
        db = Database()
        self.addCleanup(db.close)
        command = runfiles.command("monorepo/bazel/postgres/testing/_database_upgrade")
        env = dict(os.environ, DATABASE_URL=db.url)
        env.pop("CONCORD_JWT_SECRET", None)
        env["DOCKER_HOST"] = "unix:///missing/docker.sock"
        subprocess.run(command, env=env, check=True, timeout=30)
        with db.connection() as conn, conn.cursor() as cursor:
            cursor.execute("INSERT INTO notes (body) VALUES ('kept')")

        subprocess.run(command, env=env, check=True, timeout=30)
        with db.connection() as conn, conn.cursor() as cursor:
            cursor.execute("SELECT version_num FROM alembic_version")
            self.assertEqual(cursor.fetchall(), [("001",)])
            cursor.execute("SELECT body FROM notes")
            self.assertEqual(cursor.fetchall(), [("kept",)])
