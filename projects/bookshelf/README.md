# Bookshelf API

Bookshelf is a FastAPI service for creating, listing, updating and deleting books.

## Run locally

Start Docker and run `bazel run //projects/bookshelf:dev`. For automatic reloads,
use `ibazel run --config=dev //projects/bookshelf:dev`. Open
[the API docs](http://localhost:8000/docs) or check `curl http://localhost:8000/ping`.

The devserver creates a persistent database for this worktree on the shared
`monorepo-postgres` server, applies pending migrations and sets `DATABASE_URL`.
Stopping the app leaves the database available for the next launch. The first
launch starts with an empty shelf. Existing SQLite files such as
`~/Downloads/bookshelf.db` are left alone and their contents are not imported.

To run against an existing, migrated Postgres database, export `DATABASE_URL`
and run `bazel run //projects/bookshelf/main:main_bin`.

## Use the API

```sh
curl -X POST http://localhost:8000/books/ -H 'Content-Type: application/json' \
  -d '{"name":"Kindred","author":"Octavia Butler"}'
curl http://localhost:8000/books/
```

Use the returned integer ID with `GET`, `PUT` or `DELETE` on `/books/{id}`.
A partial update can change the name, author or both.

## Develop and test

Run `bazel test //projects/bookshelf/...` with Docker running. API tests load
the compiled schema into a fresh database per test. The schema check verifies
the migration history against the models.

After changing `db/models.py`, run the following commands and review the new
revision in `db/migrations/` before committing it.

```sh
bazel run //projects/bookshelf/db:database.generate -- -m "Describe the change"
bazel run //:autofix
bazel test //projects/bookshelf/db:database.check
```

The separate student exercises in `tutorial/` still use SQLite.
