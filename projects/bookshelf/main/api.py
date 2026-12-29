from fastapi import FastAPI, Request, status
from fastapi.responses import JSONResponse
from sqlalchemy import Engine
from sqlalchemy.orm import sessionmaker

from common.python.fastapi.health import create_health_router
from projects.bookshelf.main.books import router as books_router
from projects.bookshelf.main.errors import EntityDoesNotExistError


def create_app(engine: Engine) -> FastAPI:
    app = FastAPI()
    app.state.sessions = sessionmaker(bind=engine, autoflush=False)
    app.include_router(create_health_router())
    app.include_router(books_router)
    app.add_exception_handler(EntityDoesNotExistError, entity_not_found_handler)
    return app


async def entity_not_found_handler(
    _: Request, exc: EntityDoesNotExistError
) -> JSONResponse:
    return JSONResponse(
        status_code=status.HTTP_404_NOT_FOUND,
        content={"error": "EntityDoesNotExistError", "message": exc.message},
    )
