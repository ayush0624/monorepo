import secrets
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
        endpoint = self.server.shared("test")
        self.assertEqual(urlsplit(endpoint).hostname, "127.0.0.1")
        with closing(psycopg2.connect(endpoint)) as admin:
            self.assertEqual(admin.info.dbname, "postgres")

    def _remove_servers(self, purpose: str) -> None:
        labels = {"label": f"monorepo.postgres.{purpose}=true"}
        for container in self.client.containers.list(all=True, filters=labels):
            container.remove(force=True)

    def test_simultaneous_startup_shares_one_new_server(self) -> None:
        purpose = secrets.token_hex(12)
        self.addCleanup(self._remove_servers, purpose)
        with ThreadPoolExecutor(max_workers=2) as pool:
            first = pool.submit(self.server.shared, purpose)
            second = pool.submit(self.server.shared, purpose)
            self.assertEqual(
                urlsplit(first.result()).port, urlsplit(second.result()).port
            )

    def test_rejects_missing_purpose(self) -> None:
        with self.assertRaisesRegex(ValueError, "purpose"):
            self.server.shared("")
