import unittest
from concurrent.futures import ThreadPoolExecutor
from contextlib import closing
from urllib.parse import urlsplit

import docker
import psycopg2

from common.python.postgres.runtime import Postgres


class PostgresRuntimeTest(unittest.TestCase):
    def setUp(self) -> None:
        super().setUp()
        self.client = self.enterContext(closing(docker.from_env()))
        self.server = Postgres.from_local_env(self.client)

    def test_shared_endpoint_accepts_admin_connections(self) -> None:
        endpoint = self.server.shared()
        self.assertEqual(urlsplit(endpoint).hostname, "127.0.0.1")
        with closing(psycopg2.connect(endpoint)) as admin:
            self.assertEqual(admin.info.dbname, "postgres")

    def test_simultaneous_clients_use_the_same_persistent_container(self) -> None:
        with ThreadPoolExecutor(max_workers=2) as pool:
            first = pool.submit(self.server.shared)
            second = pool.submit(self.server.shared)
            self.assertEqual(
                urlsplit(first.result()).port, urlsplit(second.result()).port
            )
        container = self.client.containers.get("monorepo-postgres")
        self.assertFalse(container.attrs["HostConfig"]["AutoRemove"])
        self.assertEqual(container.labels["monorepo.postgres.shared"], "true")
