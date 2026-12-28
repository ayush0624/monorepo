from projects.bookshelf.main.testing.base import BookshelfTestCase


class TestPingEndpoint(BookshelfTestCase):
    def test_ping_returns_pong(self):
        response = self.client.get("/ping")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), {"message": "pong"})


class TestGetAllBooks(BookshelfTestCase):
    def test_get_all_books_empty(self):
        response = self.client.get("/books/")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), [])

    def test_get_all_books_with_data(self):
        first = self.create_book("The Great Gatsby", "F. Scott Fitzgerald")
        second = self.create_book("1984", "George Orwell")

        response = self.client.get("/books/")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), [first, second])


class TestGetBookById(BookshelfTestCase):
    def test_get_book_by_id_success(self):
        book = self.create_book("To Kill a Mockingbird", "Harper Lee")
        response = self.client.get(f"/books/{book['id']}")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), book)

    def test_get_book_by_id_not_found(self):
        response = self.client.get("/books/999")
        self.assertEqual(response.status_code, 404)
        self.assertEqual(response.json()["error"], "EntityDoesNotExistError")


class TestCreateBook(BookshelfTestCase):
    def test_create_book_success(self):
        book = self.create_book("Pride and Prejudice", "Jane Austen")
        self.assertEqual(book["name"], "Pride and Prejudice")
        self.assertEqual(book["author"], "Jane Austen")
        self.assertIsInstance(book["id"], int)

    def test_create_book_missing_name(self):
        response = self.client.post("/books/", json={"author": "Jane Austen"})
        self.assertEqual(response.status_code, 422)

    def test_create_book_missing_author(self):
        response = self.client.post("/books/", json={"name": "Pride and Prejudice"})
        self.assertEqual(response.status_code, 422)

    def test_create_multiple_books(self):
        first = self.create_book("Book 1", "Author 1")
        second = self.create_book("Book 2", "Author 2")
        self.assertNotEqual(first["id"], second["id"])


class TestUpdateBook(BookshelfTestCase):
    def assert_update(self, changes):
        book = self.create_book()
        response = self.client.put(f"/books/{book['id']}", json=changes)
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), {**book, **changes})

    def test_update_book_name_only(self):
        self.assert_update({"name": "Updated Name"})

    def test_update_book_author_only(self):
        self.assert_update({"author": "Updated Author"})

    def test_update_book_both_fields(self):
        self.assert_update({"name": "Updated Name", "author": "Updated Author"})

    def test_update_book_not_found(self):
        response = self.client.put("/books/999", json={"name": "Updated Name"})
        self.assertEqual(response.status_code, 404)
        self.assertEqual(response.json()["error"], "EntityDoesNotExistError")

    def test_update_book_no_changes(self):
        self.assert_update({})


class TestDeleteBook(BookshelfTestCase):
    def test_delete_book_success(self):
        book = self.create_book("Book to Delete", "Some Author")
        path = f"/books/{book['id']}"
        response = self.client.delete(path)
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), book)

        response = self.client.get(path)
        self.assertEqual(response.status_code, 404)
        self.assertEqual(response.json()["error"], "EntityDoesNotExistError")

    def test_delete_book_not_found(self):
        response = self.client.delete("/books/999")
        self.assertEqual(response.status_code, 404)
        self.assertEqual(response.json()["error"], "EntityDoesNotExistError")

    def test_delete_book_verify_list(self):
        first = self.create_book("Book 1", "Author 1")
        second = self.create_book("Book 2", "Author 2")
        self.client.delete(f"/books/{first['id']}")

        response = self.client.get("/books/")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), [second])
