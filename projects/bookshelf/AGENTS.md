# Bookshelf

Keep the Bookshelf API in `main/` and the separate student exercises in `tutorial/`.
Start Docker and run `bazel run //projects/bookshelf:dev` or
`ibazel run --config=dev //projects/bookshelf:dev` for watched development.

Use the shared Postgres tooling. Define SQLAlchemy models in `db/models.py`,
generate revisions with `bazel run //projects/bookshelf/db:database.generate -- -m "Describe the change"`,
review them, then run autofix and `bazel test //projects/bookshelf/...`.
The devserver applies migrations and supplies `DATABASE_URL`. Keep engine
creation at the application boundary and pass the engine to `create_app`.
Use `Depends(get_db)` for a request-scoped session. Keep schema creation out of app startup.

Inherit `projects.bookshelf.main.testing.base.BookshelfTestCase` for API tests.
It provides a fresh Postgres database, `self.client` and `self.create_book()`.
Declare `//projects/bookshelf/db:database.schema` as data for each test target
using that base. Run `bazel test //projects/bookshelf/main/tests:test_api`
for CRUD or `bazel test //projects/bookshelf/main/tests:test_health` for ping.
