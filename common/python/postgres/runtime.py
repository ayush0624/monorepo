"""Start and reuse local Postgres servers from the pinned image."""

from __future__ import annotations

import secrets
import time
from contextlib import closing
from urllib.parse import quote

import psycopg2
from docker import DockerClient

from common.python.docker.loader.image import ImageLoader
from common.python.docker.runtime import Runtime
from common.python.runfiles import runfiles


class Postgres:
    def __init__(self, containers: Runtime) -> None:
        self._containers = containers

    @classmethod
    def from_local_env(cls, client: DockerClient) -> Postgres:
        archive = runfiles.path("monorepo/bazel/postgres/image/load/tarball.tar")
        id_file = runfiles.path("monorepo/bazel/postgres/image/image.id")
        return cls(Runtime(client, ImageLoader(archive, id_file)))

    def shared(self, purpose: str) -> str:
        """Return a ready admin URL for the given purpose and pinned image."""
        if not purpose:
            raise ValueError("A shared Postgres server requires a purpose")
        digest = self._containers.image_id.removeprefix("sha256:")
        container = self._containers.shared(
            name=f"monorepo-postgres-{purpose}-{digest[:12]}",
            labels={f"monorepo.postgres.{purpose}": "true"},
            environment={"POSTGRES_PASSWORD": secrets.token_urlsafe(24)},
            port="5432/tcp",
        )
        bindings = container.ports["5432/tcp"]
        if len(bindings) != 1 or bindings[0]["HostIp"] != "127.0.0.1":
            raise RuntimeError("Expected a single loopback Postgres port")
        port = int(bindings[0]["HostPort"])
        environment = dict(
            item.split("=", 1)
            for item in container.attrs["Config"]["Env"]
            if "=" in item
        )
        password = environment.get("POSTGRES_PASSWORD")
        if not password:
            raise RuntimeError("Missing Postgres credentials")
        endpoint = f"postgresql://postgres:{quote(password, safe='')}@127.0.0.1:{port}/postgres?sslmode=disable"
        self._wait_ready(endpoint)
        return endpoint

    @staticmethod
    def _wait_ready(endpoint: str) -> None:
        deadline = time.monotonic() + 60
        while True:
            try:
                with closing(psycopg2.connect(endpoint, connect_timeout=2)):
                    return
            except psycopg2.OperationalError:
                if time.monotonic() >= deadline:
                    raise
                time.sleep(0.2)
