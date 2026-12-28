# Bookshelf

The FastAPI app lives in `main/`. Keep learning exercises in `tutorial/` and PostgreSQL examples in `postgres/`. Run `bazel run //projects/bookshelf/main:main_bin`.

Inherit `projects.bookshelf.main.testing.base.BookshelfTestCase` for the isolated SQLite database, `self.client`, and `self.create_book()`. Run `bazel test //projects/bookshelf/main/tests:test_api` and append `--test_arg=-k --test_arg=ping` to select a subset.
