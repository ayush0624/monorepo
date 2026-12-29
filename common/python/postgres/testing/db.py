"""Isolated database lifetime on a shared test server."""

import secrets
from collections.abc import Iterator
from contextlib import contextmanager

from psycopg2 import sql
from psycopg2.extensions import connection


@contextmanager
def database(admin: connection, endpoint: str) -> Iterator[str]:
    admin.autocommit = True
    name = "test_" + secrets.token_hex(16)
    identifier = sql.Identifier(name)
    with admin.cursor() as cursor:
        cursor.execute(sql.SQL("CREATE DATABASE {}").format(identifier))
        try:
            yield f"{endpoint}/{name}?sslmode=disable"
        finally:
            cursor.execute(sql.SQL("DROP DATABASE {} WITH (FORCE)").format(identifier))
