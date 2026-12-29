"""Disposable databases on the shared Postgres test container."""

from collections.abc import Iterator
from contextlib import closing, contextmanager

import docker

from common.python.docker.loader import ImageLoader
from common.python.docker.runtime import Runtime
from common.python.postgres.testing.db import database
from common.python.postgres.testing.runtime import Postgres
from common.python.runfiles import runfiles


@contextmanager
def postgres_database() -> Iterator[str]:
    """Yield a fresh database URL and drop the database on exit."""
    image = ImageLoader(runfiles.path("monorepo/bazel/postgres/image/load/tarball.tar"))
    with closing(docker.from_env()) as client:
        server = Postgres(Runtime(client, image))
        endpoint = server.endpoint()
        with (
            closing(server.connect(endpoint)) as admin,
            database(admin, endpoint) as url,
        ):
            yield url
