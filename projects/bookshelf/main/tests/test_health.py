from common.python.fastapi.testing.base import FastAPITestCase
from projects.bookshelf.main.api import create_app
from projects.bookshelf.main.db import postgres_engine


class TestPingEndpoint(FastAPITestCase):
    def test_ping_returns_pong(self):
        engine = postgres_engine("postgresql://127.0.0.1:1/unavailable")
        self.addCleanup(engine.dispose)
        client = self.create_client(create_app(engine))
        response = client.get("/ping")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), {"message": "pong"})
