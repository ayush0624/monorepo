import unittest

from fastapi import Depends, FastAPI, HTTPException

from common.python.fastapi.health import create_health_router
from common.python.fastapi.testing.base import FastAPITestCase


class HealthRouterTest(FastAPITestCase):
    def test_ping(self):
        app = FastAPI()
        app.include_router(create_health_router())
        response = self.create_client(app).get("/ping")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), {"message": "pong"})

    def test_openapi_describes_ping_response(self):
        app = FastAPI()
        app.include_router(create_health_router())
        schema = app.openapi()
        success = schema["paths"]["/ping"]["get"]["responses"]["200"]
        self.assertEqual(
            success["content"]["application/json"]["schema"]["$ref"],
            "#/components/schemas/PingResponse",
        )
        model = schema["components"]["schemas"]["PingResponse"]
        self.assertIn("message", model["required"])
        self.assertEqual(model["properties"]["message"]["const"], "pong")

    def test_async_check_can_reject_a_probe(self):
        async def check() -> None:
            raise HTTPException(status_code=503, detail="Unavailable")

        app = FastAPI()
        app.include_router(create_health_router(check=check))
        response = self.create_client(app).get("/ping")
        self.assertEqual(response.status_code, 503)
        self.assertEqual(response.json(), {"detail": "Unavailable"})

    def test_check_is_scoped_to_one_app_and_runs_per_request(self):
        maintenance = self.temp_dir() / "maintenance"

        def check() -> None:
            if maintenance.exists():
                raise HTTPException(status_code=503, detail="Under maintenance")

        app = FastAPI()
        app.include_router(create_health_router(check=check))
        client = self.create_client(app)
        other = FastAPI()
        other.include_router(create_health_router())

        maintenance.touch()
        response = client.get("/ping")
        self.assertEqual(response.status_code, 503)
        self.assertEqual(response.json(), {"detail": "Under maintenance"})
        self.assertEqual(self.create_client(other).get("/ping").status_code, 200)

        maintenance.unlink()
        self.assertEqual(client.get("/ping").status_code, 200)


class ClientIsolationTest(unittest.TestCase):
    def test_cleanup_restores_existing_dependencies(self):
        app = FastAPI()

        def greeting():
            return "hello"

        @app.get("/")
        def index(message: str = Depends(greeting)):
            return message

        app.dependency_overrides[greeting] = lambda: "existing"
        original = app.dependency_overrides

        case = FastAPITestCase()
        try:
            client = case.create_client(app, overrides={greeting: lambda: "test"})
            self.assertEqual(client.get("/").json(), "test")
        finally:
            case.doCleanups()

        self.assertIs(app.dependency_overrides, original)
        self.assertEqual(app.dependency_overrides[greeting](), "existing")
