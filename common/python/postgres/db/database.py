"""Manage disposable databases on an existing Postgres server."""

import logging
import secrets
from collections.abc import Iterator
from contextlib import closing, contextmanager
from pathlib import Path
from urllib.parse import urlsplit

import psycopg2
from psycopg2 import sql
from psycopg2.extensions import cursor


@contextmanager
def admin_cursor(endpoint: str) -> Iterator[cursor]:
    """Run database lifecycle commands outside a transaction."""
    with closing(psycopg2.connect(endpoint, connect_timeout=5)) as admin:
        admin.autocommit = True
        with admin.cursor() as commands:
            yield commands


@contextmanager
def database(endpoint: str, *, schema: Path | None = None) -> Iterator[str]:
    """Create a disposable database and optionally install a SQL schema."""
    name = "tmp_" + secrets.token_hex(16)
    identifier = sql.Identifier(name)
    create = sql.SQL("CREATE DATABASE {} ALLOW_CONNECTIONS false").format(identifier)
    with admin_cursor(endpoint) as admin:
        admin.execute(create)
    try:
        # Revoke public access before other test logins can connect.
        with admin_cursor(endpoint) as admin:
            admin.execute(
                sql.SQL("REVOKE ALL ON DATABASE {} FROM PUBLIC").format(identifier)
            )
            admin.execute(
                sql.SQL("ALTER DATABASE {} ALLOW_CONNECTIONS true").format(identifier)
            )
        url = urlsplit(endpoint)._replace(path=f"/{name}").geturl()
        if schema is not None:
            script = schema.read_text(encoding="utf-8")
            if script.strip():
                with admin_cursor(url) as commands:
                    commands.execute(script)
        yield url
    finally:
        with admin_cursor(endpoint) as admin:
            admin.execute(
                "SELECT count(*) FROM pg_stat_activity WHERE datname = %s AND backend_type = 'client backend'",
                (name,),
            )
            (count,) = admin.fetchone()
            if count:
                logging.warning(
                    "Dropping Postgres database %s with %d open connections",
                    name,
                    count,
                )
            admin.execute(sql.SQL("DROP DATABASE {} WITH (FORCE)").format(identifier))
