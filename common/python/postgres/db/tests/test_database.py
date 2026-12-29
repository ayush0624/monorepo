import unittest
from contextlib import closing
from urllib.parse import urlsplit

import psycopg2

from common.python.postgres.db.database import database
from common.python.postgres.testing.loader import postgres_database


class DatabaseTest(unittest.TestCase):
    def setUp(self) -> None:
        super().setUp()
        self.url = self.enterContext(postgres_database())
        self.connection = self.enterContext(closing(psycopg2.connect(self.url)))

    def test_exception_drops_database_before_returning(self) -> None:
        with self.assertRaisesRegex(ValueError, "test failure"):
            with database(self.url) as url:
                name = urlsplit(url).path.removeprefix("/")
                raise ValueError("test failure")
        with self.connection.cursor() as cursor:
            cursor.execute("SELECT 1 FROM pg_database WHERE datname = %s", (name,))
            self.assertIsNone(cursor.fetchone())
