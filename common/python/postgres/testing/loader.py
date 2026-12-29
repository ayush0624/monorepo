"""Disposable databases on the shared Postgres test container."""

from collections.abc import Iterator
from contextlib import closing, contextmanager

import docker

from common.python.postgres.db.database import database
from common.python.postgres.runtime import Postgres


@contextmanager
def postgres_database() -> Iterator[str]:
    """Yield a fresh database on the same test server as Go."""
    with closing(docker.from_env()) as client:
        endpoint = Postgres.local(client).shared("test")
    with database(endpoint) as url:
        yield url
