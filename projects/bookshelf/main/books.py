from fastapi import APIRouter, Depends
from pydantic import BaseModel, ConfigDict
from sqlalchemy import select
from sqlalchemy.orm import Session

from projects.bookshelf.db.models import Book
from projects.bookshelf.main.db import get_db
from projects.bookshelf.main.errors import EntityDoesNotExistError


class Create(BaseModel):
    name: str
    author: str


class Update(BaseModel):
    name: str | None = None
    author: str | None = None


class Response(Create):
    model_config = ConfigDict(from_attributes=True)

    id: int


router = APIRouter(prefix="/books", tags=["books"])


def get_book(id: int, db: Session) -> Book:
    book = db.get(Book, id)
    if book is None:
        raise EntityDoesNotExistError(message=f"book with ID {id} was not found in DB")
    return book


@router.get("/", response_model=list[Response])
def get_all_books(db: Session = Depends(get_db)):
    return db.scalars(select(Book).order_by(Book.id)).all()


@router.get("/{id}", response_model=Response)
def get_book_by_id(id: int, db: Session = Depends(get_db)) -> Book:
    return get_book(id, db)


@router.post("/", response_model=Response)
def create_new_book(input_book: Create, db: Session = Depends(get_db)) -> Book:
    book = Book(**input_book.model_dump())
    db.add(book)
    db.commit()
    db.refresh(book)
    return book


@router.put("/{id}", response_model=Response)
def update_existing_book(
    id: int, input_book: Update, db: Session = Depends(get_db)
) -> Book:
    book = get_book(id, db)
    if input_book.name:
        book.name = input_book.name
    if input_book.author:
        book.author = input_book.author
    db.commit()
    db.refresh(book)
    return book


@router.delete("/{id}", response_model=Response)
def delete_existing_book(id: int, db: Session = Depends(get_db)) -> Book:
    book = get_book(id, db)
    db.delete(book)
    db.commit()
    return book
