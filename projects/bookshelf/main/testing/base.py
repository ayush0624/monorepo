from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker
from sqlalchemy.pool import StaticPool

from common.python.fastapi.testing.base import FastAPITestCase
from projects.bookshelf.main.api import app
from projects.bookshelf.main.db import Base, get_db


class BookshelfTestCase(FastAPITestCase):
    def setUp(self):
        super().setUp()
        # Keep one in-memory database across the request threads of this test.
        engine = create_engine(
            "sqlite://", poolclass=StaticPool, connect_args={"check_same_thread": False}
        )
        self.addCleanup(engine.dispose)
        Base.metadata.create_all(engine)
        sessions = sessionmaker(bind=engine, autoflush=False)

        def test_db():
            with sessions() as session:
                yield session

        self.client = self.create_client(app, overrides={get_db: test_db})

    def create_book(self, name="Original Name", author="Original Author"):
        response = self.client.post("/books/", json={"name": name, "author": author})
        self.assertEqual(response.status_code, 200)
        return response.json()
