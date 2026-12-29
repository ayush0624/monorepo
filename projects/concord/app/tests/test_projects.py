from common.python.fastapi.testing.base import FastAPITestCase
from common.python.postgres.testing.loader import Database
from projects.concord.app.api import create_app
from projects.concord.app.common.db import postgres_engine


class ConcordTestCase(FastAPITestCase):
    def setUp(self) -> None:
        super().setUp()
        database = Database("projects/concord/db/database.schema.sql")
        self.addCleanup(database.close)
        engine = postgres_engine(database.url)
        self.addCleanup(engine.dispose)
        self.client = self.create_client(create_app(engine, jwt_secret="test-only"))

    def register(self, name: str) -> str:
        email = f"{name}@example.com"
        response = self.client.post(
            "/users/",
            json={
                "first_name": name,
                "last_name": "Tester",
                "email": email,
                "password": "correct",
            },
        )
        self.assertEqual(response.status_code, 201)
        return email

    def sign_in(self, name: str) -> dict[str, str]:
        email = self.register(name)
        response = self.client.post(
            "/login", data={"username": email, "password": "correct"}
        )
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json()["token_type"], "bearer")
        return {"Authorization": f"Bearer {response.json()['access_token']}"}


class TestLogin(ConcordTestCase):
    def test_login_grants_access_to_protected_route(self) -> None:
        headers = self.sign_in("owner")
        response = self.client.get("/projects/", headers=headers)
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), [])

    def test_wrong_password_does_not_issue_token(self) -> None:
        email = self.register("owner")
        response = self.client.post(
            "/login", data={"username": email, "password": "wrong"}
        )
        self.assertEqual(response.status_code, 403)
        self.assertNotIn("access_token", response.json())

    def test_anonymous_request_is_rejected(self) -> None:
        response = self.client.get("/projects/")
        self.assertEqual(response.status_code, 401)


class TestProjects(ConcordTestCase):
    def setUp(self) -> None:
        super().setUp()
        self.owner = self.sign_in("owner")
        created = self.client.post(
            "/projects/",
            headers=self.owner,
            json={"name": "Private", "description": "Original"},
        )
        self.assertEqual(created.status_code, 201)
        self.path = f"/projects/{created.json()['id']}"

    def assert_original_project(self) -> None:
        response = self.client.get(self.path, headers=self.owner)
        self.assertEqual(response.status_code, 200)
        project = response.json()
        self.assertEqual(project["name"], "Private")
        self.assertEqual(project["description"], "Original")
        self.assertEqual(project["owner"]["email"], "owner@example.com")

    def test_created_project_belongs_to_signed_in_user(self) -> None:
        self.assert_original_project()

    def test_owner_can_read_updated_project_in_a_new_request(self) -> None:
        response = self.client.put(
            self.path,
            headers=self.owner,
            json={"name": "Updated", "description": "New"},
        )
        self.assertEqual(response.status_code, 200)
        saved = self.client.get(self.path, headers=self.owner)
        self.assertEqual(saved.status_code, 200)
        self.assertEqual(saved.json()["name"], "Updated")
        self.assertEqual(saved.json()["owner"]["email"], "owner@example.com")

    def test_owner_can_delete_project(self) -> None:
        self.assertEqual(
            self.client.delete(self.path, headers=self.owner).status_code, 204
        )
        self.assertEqual(
            self.client.get(self.path, headers=self.owner).status_code, 404
        )

    def test_listing_excludes_other_users_projects(self) -> None:
        other = self.sign_in("other")
        created = self.client.post(
            "/projects/",
            headers=other,
            json={"name": "Other project", "description": "Personal"},
        )
        self.assertEqual(created.status_code, 201)
        response = self.client.get("/projects/", headers=other)
        self.assertEqual(response.status_code, 200)
        self.assertEqual([p["name"] for p in response.json()], ["Other project"])

    def test_other_user_cannot_read_by_id(self) -> None:
        response = self.client.get(self.path, headers=self.sign_in("other"))
        self.assertEqual(response.status_code, 401)

    def test_other_user_cannot_edit(self) -> None:
        response = self.client.put(
            self.path,
            headers=self.sign_in("other"),
            json={"name": "Changed", "description": "Changed"},
        )
        self.assertEqual(response.status_code, 401)
        self.assert_original_project()

    def test_other_user_cannot_delete(self) -> None:
        response = self.client.delete(self.path, headers=self.sign_in("other"))
        self.assertEqual(response.status_code, 401)
        self.assert_original_project()
