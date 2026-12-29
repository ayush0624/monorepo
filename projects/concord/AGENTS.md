# Concord

Run `bazel run //projects/concord:dev` with Docker running and `CONCORD_JWT_SECRET` set in the environment or `~/.env`. Use `ibazel run --config=dev //projects/concord:dev` when watching changes. The devserver supplies `DATABASE_URL`. Direct launches of `//projects/concord/app:app_bin` require a provisioned database and an explicit `DATABASE_URL`. Keep secrets out of build actions.

Register feature routers in `app/api.py`. Inject SQLAlchemy sessions with `Depends(get_db)` from `app/common/db.py`. Preserve ownership checks on CRUD operations. JWT handling lives in `app/common/oath2.py` and password handling in `app/common/utils.py`.

Test Concord behavior with `bazel test //projects/concord/...`. Use the shared Postgres test loader with `projects/concord/db/database.schema.sql` for isolated API tests. Keep migration infrastructure tests in `bazel/postgres/`.

## Migrations

After changing `app/common/models.py`, run `bazel run //projects/concord/db:database.generate -- -m "description"`. Review the revision in `db/migrations/`, run `bazel run //:autofix`, then `bazel test //projects/concord/db:database.check`. The shared devserver applies committed migrations on startup. Preserve existing revision IDs.
