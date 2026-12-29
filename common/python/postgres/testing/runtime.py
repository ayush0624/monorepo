"""Connect to the test container shared with common/go/postgres."""

import secrets
import time
from urllib.parse import quote

import psycopg2
from psycopg2.extensions import connection

from common.python.docker.runtime import Runtime


class Postgres:
    def __init__(self, containers: Runtime) -> None:
        self._containers = containers

    def endpoint(self) -> str:
        digest = self._containers.image_id.removeprefix("sha256:")
        container = self._containers.shared(
            name=f"monorepo-postgres-test-{digest[:12]}",
            labels={"monorepo.postgres.test": "true"},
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
        return f"postgresql://postgres:{quote(password, safe='')}@127.0.0.1:{port}"

    def connect(self, endpoint: str) -> connection:
        deadline = time.monotonic() + 60
        while True:
            try:
                return psycopg2.connect(
                    f"{endpoint}/postgres?sslmode=disable", connect_timeout=2
                )
            except psycopg2.OperationalError:
                if time.monotonic() >= deadline:
                    raise
                time.sleep(0.2)
