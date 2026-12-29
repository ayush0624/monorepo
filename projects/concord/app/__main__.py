import uvicorn

from projects.concord.app.api import create_app
from projects.concord.app.common.config import Settings
from projects.concord.app.common.db import postgres_engine


if __name__ == "__main__":
    settings = Settings()
    engine = postgres_engine(settings.database_url)
    try:
        uvicorn.run(create_app(engine, settings.jwt_secret), host="0.0.0.0", port=8000)
    finally:
        engine.dispose()
