import unittest
from contextlib import closing
from urllib.parse import urlsplit

import psycopg2

from common.python.postgres.db import database as db
from common.python.postgres.testing.loader import Database


class DatabaseTest(unittest.TestCase):
    def setUp(self) -> None:
        super().setUp()
        self.admin = Database()
        self.addCleanup(self.admin.close)

    def test_exception_drops_database_before_returning(self) -> None:
        with self.assertRaisesRegex(ValueError, "test failure"):
            with db.database(self.admin.url) as url:
                name = urlsplit(url).path.removeprefix("/")
                raise ValueError("test failure")
        with self.admin.connection() as conn, conn.cursor() as cursor:
            cursor.execute("SELECT 1 FROM pg_database WHERE datname = %s", (name,))
            self.assertIsNone(cursor.fetchone())

    def test_open_connection_is_reported_and_dropped(self) -> None:
        with self.assertLogs(level="WARNING"):
            with db.database(self.admin.url) as url:
                self.enterContext(closing(psycopg2.connect(url)))
        with self.admin.connection() as conn, conn.cursor() as cursor:
            cursor.execute(
                "SELECT 1 FROM pg_database WHERE datname = %s",
                (urlsplit(url).path.removeprefix("/"),),
            )
            self.assertIsNone(cursor.fetchone())
