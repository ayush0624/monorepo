from fastapi import FastAPI, status, Request
from fastapi.responses import JSONResponse
from common.python.fastapi.health import create_health_router
from projects.bookshelf.main.books import router as books_router
from projects.bookshelf.main.errors import EntityDoesNotExistError
from projects.bookshelf.main.db import init_db

app = FastAPI()
app.include_router(create_health_router())
app.include_router(books_router)


@app.on_event("startup")
def on_startup():
    init_db()


@app.exception_handler(EntityDoesNotExistError)
async def entity_not_found_handler(
    _: Request, exc: EntityDoesNotExistError
) -> JSONResponse:
    return JSONResponse(
        status_code=status.HTTP_404_NOT_FOUND,
        content={"error": "EntityDoesNotExistError", "message": exc.message},
    )
