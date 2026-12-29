from common.python.fastapi.testing.base import FastAPITestCase
from projects.concord.app.api import create_app
from projects.concord.app.common.db import postgres_engine


class TestPingEndpoint(FastAPITestCase):
    def test_ping_needs_no_database_connection(self) -> None:
        engine = postgres_engine("postgresql://127.0.0.1:1/unavailable")
        self.addCleanup(engine.dispose)
        client = self.create_client(create_app(engine, jwt_secret="test-only"))
        response = client.get("/ping")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), {"message": "pong"})
