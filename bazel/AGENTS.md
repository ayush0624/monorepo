# Bazel tooling

## BuildBuddy cache

Bazel uses the shared BuildBuddy cache by default. Set `BUILDBUDDY_API_KEY` in your environment or `~/.env` with a separate local key. Only use write keys on trusted checkouts. Use `bazel test --config=no-buildbuddy //...` without credentials. This disables both the cache and build event uploads but still permits dependency downloads. Build logs and results normally go to https://ayushmonorepo.buildbuddy.io.

CI uploads only from `master` through the protected `buildbuddy-write` environment. Same-repository PRs use a read-only key. Forks and jobs without keys use only the runner cache.

CI runs `bazel test --config=ci //...` on ARM64 Ubuntu with Clang and Swift. Gazelle tags macOS apps with `macos-bundle` so the CI config can skip them before Apple toolchain resolution. The native Swift tests cover models and storage. Regular CI does not compile the SwiftUI app.

To cross-compile the app, dispatch Bazel CI on `master` with `build_budget_app` enabled. Use a dedicated self-hosted Linux runner on Apple hardware labeled `apple-hardware`, with Bazelisk available as `bazel` and a private SDK archive at `/opt/apple-sdks/apple-sdks-27.2.tar.gz`. Restrict runner access to the trusted workflow on `master`. This job disables BuildBuddy and keeps the SDK and build outputs on the runner. It cannot run macOS binaries.

## Homebrew and external binaries

To publish a Go CLI, put `# gazelle:brew install :BINARY as FORMULA` directly below the loads and run `bazel run //:autofix`. On the next line, optionally add `# gazelle:brew link_runfiles :BINARY @repo//:tool, @other//:helper` to package external executables and make them available to tests in the subtree. Gazelle generates a separate `:install` target alongside the standard `go_binary`.

Pin third-party host archives in `bazel/binaries.lock.json` and import their repositories with `use_repo(binaries, ...)` in `MODULE.bazel`. Use `common/go/runfiles` to resolve Bazel data dependencies in Go.

## Postgres databases

Use the shared `monorepo-postgres` container for all local Postgres work on a Docker daemon. Tests and migration checks create isolated databases and drop them on cleanup. Devservers keep a database per worktree and target and apply pending migrations before starting apps. Leave the container running. Removing it can disconnect the development data volume.

Import SQLAlchemy normally. Gazelle resolves `sqlalchemy` imports to `//bazel/python:sqlalchemy`, which includes the dynamically loaded psycopg2 driver. Use `postgresql+psycopg2` for Postgres engines.

Applications and tests in any language can use the same Postgres database definition. Author the schema in two Python libraries. One contains `models.py` exposing SQLAlchemy’s `Base.metadata` and the other contains the Alembic revisions.

Add `# gazelle:postgres_database NAME MODELS MIGRATIONS` below the loads in the database BUILD file. Supply the target name and both library labels explicitly. For example, in `app/db/BUILD.bazel` with `# gazelle:python_generation_mode file`, use `# gazelle:postgres_database database :models //app/db/migrations`.

For the first revision, create `app/db/migrations/BUILD.bazel` with `# gazelle:python_generation_mode package` and run `bazel run //:autofix`. Run `bazel run //app/db:database.generate -- -m "Initial schema"` and review the revision. Run autofix again to replace the empty placeholder with the migrations library, then run `bazel test //app/db:database.check`.

Build `//app/db:database.schema` to compile `Base.metadata` into `database.schema.sql` without running Docker. The SQL contains model-defined objects only. Keep coverage for data migrations and migration-only objects in migration tests. The `database.check` target checks both the SQL and the committed revisions against the models on separate disposable databases.

Add `# gazelle:data :test_crud //app/db:database.schema` below the loads in a test package and run autofix. Gazelle adds the file to the ordinary test target’s `data` list and preserves existing entries.

Import `Database` from `common.python.postgres.testing.loader`. Create `db = Database("app/db/database.schema.sql")` and immediately register `self.addCleanup(db.close)`. Use `db.url` for application engines or `with db.connection() as conn:` for a single transaction. Register pool cleanup after database cleanup so pools close first. Infrastructure tests can use `Database()` for an empty database with admin access.

In Go tests, call `postgrestest.NewDatabase(t, "app/db/database.schema.sql")` from `common/go/postgres/testing`. Pass `db.URL()` to the application and register pool cleanup with `t.Cleanup`. The loader registers database cleanup automatically. Omit the schema argument for an empty admin database.

## Python

All Python dependencies are managed through `bazel/python/packages.in`. After modifying this file, run:
```bash
bazel run //bazel/python:requirements.update
bazel run //bazel/python:gazelle_python_manifest.update
```

List direct package names in `packages.in`, including any required extras. The first command uses Bazel's uv to resolve a universal PEP 751 lockfile at `bazel/python/pylock.toml`. The second refreshes Gazelle's import map from Pycross. Both `@pypi` and `//:create_venv` use the same lockfile.

In VS Code, choose **Tasks: Run Task** → **Python: Refresh virtual environment**. This runs `bazel run //:sync_venv`, which creates or updates `venv` and removes packages outside the lockfile. Select `venv/bin/python` as the interpreter if needed.

Ruff runs during builds. Use `bazel run //bazel/tools:ruff-format` or `bazel run //bazel/tools:ruff-fix` for individual formatting and lint fixes.
