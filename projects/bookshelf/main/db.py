from collections.abc import Iterator

from fastapi import Request
from sqlalchemy import Engine, create_engine, make_url
from sqlalchemy.orm import Session


def postgres_engine(database_url: str) -> Engine:
    url = make_url(database_url)
    if url.get_backend_name() != "postgresql":
        raise ValueError("Bookshelf requires a Postgres DATABASE_URL")
    return create_engine(
        url.set(drivername="postgresql+psycopg2"), hide_parameters=True
    )


def get_db(request: Request) -> Iterator[Session]:
    with request.app.state.sessions() as session:
        yield session
