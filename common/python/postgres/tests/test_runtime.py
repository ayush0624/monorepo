import unittest
from contextlib import closing
from urllib.parse import urlsplit

import docker
import psycopg2

from common.python.postgres.runtime import Postgres


class PostgresRuntimeTest(unittest.TestCase):
    def setUp(self) -> None:
        super().setUp()
        client = self.enterContext(closing(docker.from_env()))
        self.server = Postgres.local(client)

    def test_shared_endpoint_accepts_admin_connections(self) -> None:
        endpoint = self.server.shared("test")
        self.assertEqual(urlsplit(endpoint).hostname, "127.0.0.1")
        with closing(psycopg2.connect(endpoint)) as admin:
            self.assertEqual(admin.info.dbname, "postgres")

    def test_rejects_missing_purpose(self) -> None:
        with self.assertRaisesRegex(ValueError, "purpose"):
            self.server.shared("")
