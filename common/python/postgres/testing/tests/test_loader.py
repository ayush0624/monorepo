import unittest
from concurrent.futures import ThreadPoolExecutor
from contextlib import closing
from urllib.parse import urlsplit

import psycopg2

from common.python.postgres.testing.loader import Database


_SCHEMA = "bazel/postgres/testing/database.schema.sql"


class LoaderTest(unittest.TestCase):
    def test_empty_databases_share_server_and_isolate_tables(self) -> None:
        first = Database()
        self.addCleanup(first.close)
        second = Database()
        self.addCleanup(second.close)
        self.assertEqual(urlsplit(first.url).port, urlsplit(second.url).port)
        self.assertNotEqual(urlsplit(first.url).path, urlsplit(second.url).path)
        with first.connection() as conn, conn.cursor() as cursor:
            cursor.execute("CREATE TABLE records (id integer PRIMARY KEY)")
        with second.connection() as conn, conn.cursor() as cursor:
            cursor.execute("CREATE TABLE records (id integer PRIMARY KEY)")

    def _write_note(self, body: str) -> str:
        with (
            closing(Database(_SCHEMA)) as db,
            db.connection() as conn,
            conn.cursor() as cursor,
        ):
            cursor.execute("INSERT INTO notes (body) VALUES (%s) RETURNING id", (body,))
            self.assertEqual(cursor.fetchone(), (1,))
            cursor.execute("SELECT current_database(), to_regclass('alembic_version')")
            name, version_table = cursor.fetchone()
            self.assertIsNone(version_table)
            return name

    def test_concurrent_databases_isolate_commits(self) -> None:
        with ThreadPoolExecutor(max_workers=2) as pool:
            first, second = pool.map(self._write_note, ("first", "second"))
        self.assertNotEqual(first, second)

    def test_connection_commits_and_closes_without_dropping_database(self) -> None:
        db = Database(_SCHEMA)
        self.addCleanup(db.close)
        with db.connection() as conn, conn.cursor() as cursor:
            cursor.execute("INSERT INTO notes (body) VALUES ('saved')")
        self.assertTrue(conn.closed)
        with db.connection() as other, other.cursor() as cursor:
            cursor.execute("SELECT body FROM notes")
            self.assertEqual(cursor.fetchall(), [("saved",)])

    def test_connection_rolls_back_on_exception(self) -> None:
        db = Database(_SCHEMA)
        self.addCleanup(db.close)
        with self.assertRaisesRegex(ValueError, "abort"):
            with db.connection() as conn, conn.cursor() as cursor:
                cursor.execute("INSERT INTO notes (body) VALUES ('discard')")
                raise ValueError("abort")
        self.assertTrue(conn.closed)
        with db.connection() as other, other.cursor() as cursor:
            cursor.execute("SELECT count(*) FROM notes")
            self.assertEqual(cursor.fetchone(), (0,))

    def test_schema_login_cannot_access_another_database(self) -> None:
        first = Database(_SCHEMA)
        self.addCleanup(first.close)
        second = Database(_SCHEMA)
        self.addCleanup(second.close)
        target = urlsplit(first.url)._replace(path=urlsplit(second.url).path)
        with self.assertRaises(psycopg2.OperationalError):
            with closing(psycopg2.connect(target.geturl())):
                self.fail("Login allowed access to another test database")

    def test_missing_schema_fails(self) -> None:
        with self.assertRaises(FileNotFoundError):
            Database("missing/database.schema.sql")

    def test_close_reclaims_database_and_login(self) -> None:
        db = Database(_SCHEMA)
        target = urlsplit(db.url)
        db.close()
        admin = Database()
        self.addCleanup(admin.close)
        with admin.connection() as conn, conn.cursor() as cursor:
            cursor.execute(
                "SELECT EXISTS (SELECT FROM pg_database WHERE datname = %s), "
                "EXISTS (SELECT FROM pg_roles WHERE rolname = %s)",
                (target.path.removeprefix("/"), target.username),
            )
            self.assertEqual(cursor.fetchone(), (False, False))
