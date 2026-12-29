import unittest
from contextlib import closing
from urllib.parse import urlsplit

import psycopg2

from common.python.postgres.testing.loader import postgres_database


class PostgresDatabaseTest(unittest.TestCase):
    def setUp(self) -> None:
        super().setUp()
        self.url = self.enterContext(postgres_database())
        self.connection = self.enterContext(closing(psycopg2.connect(self.url)))

    def test_nested_databases_share_server_and_isolate_commits(self) -> None:
        with postgres_database() as url, closing(psycopg2.connect(url)) as other:
            self.assertEqual(urlsplit(self.url).port, urlsplit(url).port)
            for connection in (self.connection, other):
                with connection, connection.cursor() as cursor:
                    cursor.execute("CREATE TABLE records (id integer PRIMARY KEY)")
                    cursor.execute("INSERT INTO records VALUES (1)")

    def test_exception_drops_database_before_returning(self) -> None:
        with self.assertRaisesRegex(ValueError, "test failure"):
            with postgres_database() as url:
                name = urlsplit(url).path.removeprefix("/")
                raise ValueError("test failure")
        with self.connection.cursor() as cursor:
            cursor.execute("SELECT 1 FROM pg_database WHERE datname = %s", (name,))
            self.assertIsNone(cursor.fetchone())
