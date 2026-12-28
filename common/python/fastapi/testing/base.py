"""FastAPI test clients with per-test dependency overrides."""

from collections.abc import Callable, Mapping

from fastapi import FastAPI
from fastapi.testclient import TestClient

from common.python.testing.base import TestCase


class FastAPITestCase(TestCase):
    def create_client(
        self,
        app: FastAPI,
        *,
        overrides: Mapping[Callable, Callable] | None = None,
        lifespan: bool = False,
    ) -> TestClient:
        """Scope overrides to this test. Opt into app startup and shutdown explicitly."""
        if overrides:
            original = app.dependency_overrides
            app.dependency_overrides = {**original, **overrides}
            self.addCleanup(setattr, app, "dependency_overrides", original)

        client = TestClient(app)
        if lifespan:
            return self.enterContext(client)
        self.addCleanup(client.close)
        return client
