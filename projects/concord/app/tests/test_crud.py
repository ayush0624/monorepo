from common.python.fastapi.testing.base import FastAPITestCase
from projects.concord.app.api import app


class TestPingEndpoint(FastAPITestCase):
    def test_ping_returns_pong(self):
        client = self.create_client(app, lifespan=True)
        response = client.get("/ping")

        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), {"message": "pong"})
