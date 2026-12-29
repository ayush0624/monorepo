from common.python.fastapi.testing.base import FastAPITestCase
from common.python.postgres.testing.loader import Database
from projects.bookshelf.main.api import create_app
from projects.bookshelf.main.db import postgres_engine


class BookshelfTestCase(FastAPITestCase):
    def setUp(self) -> None:
        super().setUp()
        database = Database("projects/bookshelf/db/database.schema.sql")
        self.addCleanup(database.close)
        engine = postgres_engine(database.url)
        self.addCleanup(engine.dispose)
        self.client = self.create_client(create_app(engine))

    def create_book(self, name="Original Name", author="Original Author"):
        response = self.client.post("/books/", json={"name": name, "author": author})
        self.assertEqual(response.status_code, 200)
        return response.json()
