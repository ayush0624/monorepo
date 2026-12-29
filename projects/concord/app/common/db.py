from collections.abc import Iterator

from fastapi import Request
from sqlalchemy import Engine, create_engine, make_url
from sqlalchemy.orm import Session


def postgres_engine(database_url: str) -> Engine:
    url = make_url(database_url).set(drivername="postgresql+psycopg2")
    return create_engine(url, hide_parameters=True)


def get_db(request: Request) -> Iterator[Session]:
    with request.app.state.sessions() as session:
        yield session
