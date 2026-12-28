# Concord

Run `bazel run //projects/concord/app:app_bin` and test with `bazel test //projects/concord/app/tests:all`. Register feature routers from `app/projects/` and `app/users/` in `app/api.py`. Preserve ownership checks on CRUD operations.

Inject SQLAlchemy sessions with `Depends(get_db)` from `app/common/db.py`. JWT handling lives in `app/common/oath2.py` and password handling in `app/common/utils.py`. Pydantic settings read `CONCORD_DB_URL` and `CONCORD_JWT_SECRET` at runtime from the environment or `~/.env`. Keep secrets out of build actions. The development PostgreSQL image is pinned in `MODULE.bazel`.

## Migrations

Use the root `alembic.ini` and the Alembic macro from `//bazel/python:defs.bzl`. After changing `app/common/models.py`, generate a migration with `bazel run //projects/concord/db/alembic:bin -- revision --autogenerate -m "description"`. Review the generated file in `db/alembic/versions/` and verify the intended database before applying it. Use `upgrade head` to apply or `downgrade -1` to roll back one revision with the same target.
