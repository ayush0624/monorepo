"""Isolated Postgres databases for tests."""

import secrets
from collections.abc import Iterator
from contextlib import ExitStack, closing, contextmanager
from urllib.parse import urlsplit

import docker
import psycopg2
from psycopg2 import sql
from psycopg2.extensions import connection as Connection, encrypt_password

from common.python.postgres.db import database as db
from common.python.postgres.runtime import Postgres
from common.python.runfiles import runfiles


class Database:
    """Own a disposable database and its optional schema-specific login."""

    def __init__(self, schema: str | None = None) -> None:
        path = runfiles.path(f"monorepo/{schema}") if schema is not None else None
        with closing(docker.from_env()) as client:
            endpoint = Postgres.from_local_env(client).shared("test")

        with ExitStack() as resources:
            if path is None:
                self._url = resources.enter_context(db.database(endpoint))
            else:
                # Drop the database before its login so no grants survive cleanup.
                username, password = resources.enter_context(self._login(endpoint))
                url = resources.enter_context(db.database(endpoint, schema=path))
                self._grant_access(url, sql.Identifier(username))
                target = urlsplit(url)
                host = target.netloc.rsplit("@", 1)[-1]
                self._url = target._replace(
                    netloc=f"{username}:{password}@{host}"
                ).geturl()
            self._resources = resources.pop_all()

    @property
    def url(self) -> str:
        """Connection URL for application engines and pools."""
        return self._url

    @contextmanager
    def connection(self) -> Iterator[Connection]:
        """Open a session, commit on success or roll back on error, then disconnect."""
        with closing(psycopg2.connect(self.url, connect_timeout=5)) as conn, conn:
            yield conn

    def close(self) -> None:
        self._resources.close()

    @staticmethod
    @contextmanager
    def _login(endpoint: str) -> Iterator[tuple[str, str]]:
        username = "app_" + secrets.token_hex(16)
        password = secrets.token_urlsafe(24)
        role = sql.Identifier(username)
        with db.admin_cursor(endpoint) as admin:
            verifier = encrypt_password(
                password, username, admin, algorithm="scram-sha-256"
            )
            admin.execute(
                sql.SQL("CREATE ROLE {} LOGIN PASSWORD {}").format(
                    role, sql.Literal(verifier)
                )
            )
        try:
            yield username, password
        finally:
            with db.admin_cursor(endpoint) as admin:
                admin.execute(sql.SQL("DROP ROLE {}").format(role))

    @staticmethod
    def _grant_access(url: str, role: sql.Identifier) -> None:
        with db.admin_cursor(url) as admin:
            admin.execute(
                sql.SQL("GRANT CONNECT ON DATABASE {} TO {}").format(
                    sql.Identifier(admin.connection.info.dbname), role
                )
            )
            admin.execute(
                sql.SQL(
                    "GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO {}"
                ).format(role)
            )
            admin.execute(
                sql.SQL("GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO {}").format(
                    role
                )
            )
