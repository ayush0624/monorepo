import os

import uvicorn

from projects.bookshelf.main.api import create_app
from projects.bookshelf.main.db import postgres_engine


if __name__ == "__main__":
    engine = postgres_engine(os.environ["DATABASE_URL"])
    try:
        uvicorn.run(create_app(engine), host="0.0.0.0", port=8000)
    finally:
        engine.dispose()
