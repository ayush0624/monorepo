"""Manage disposable databases on an existing Postgres server."""

import secrets
from collections.abc import Iterator
from contextlib import closing, contextmanager
from urllib.parse import urlsplit

import psycopg2
from psycopg2 import sql


def _execute(endpoint: str, statement: sql.Composed) -> None:
    with closing(psycopg2.connect(endpoint, connect_timeout=5)) as admin:
        admin.autocommit = True
        with admin.cursor() as cursor:
            cursor.execute(statement)


@contextmanager
def database(endpoint: str) -> Iterator[str]:
    """Create a temporary database and drop it without holding an idle admin connection."""
    name = "tmp_" + secrets.token_hex(16)
    identifier = sql.Identifier(name)
    _execute(endpoint, sql.SQL("CREATE DATABASE {}").format(identifier))
    try:
        yield urlsplit(endpoint)._replace(path=f"/{name}").geturl()
    finally:
        _execute(endpoint, sql.SQL("DROP DATABASE {} WITH (FORCE)").format(identifier))
