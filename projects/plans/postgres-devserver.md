# Shared Postgres development and testing

**Status** — Historical proposal. Budget has been removed. Its commands and adoption plan are retained here for reference.

## Decision

Every database consumer reads `DATABASE_URL`. Concord and Budget use the same pinned Postgres image, launcher, migration tooling and test infrastructure. Each project owns its schema and persistent data. Starting Concord and Budget together must never apply one project's migrations to the other's database.

Use Python and SQLAlchemy to define schemas for all languages. Use Alembic revisions checked into Git to construct and upgrade databases. A Go supervisor manages processes and containers. Applications need only a Postgres client and their own domain code. A Swift application can ship without Python, Bazel or Docker when pointed at an already provisioned database.

## Developer workflow

Run commands from the repository root.

| Task | Proposed command |
|---|---|
| Start Concord with Postgres | `bazel run //projects/concord:dev` |
| Watch Budget on macOS | `ibazel run //projects/budget_app:dev` |
| Generate a revision after editing models | `bazel run //projects/budget_app/db:database.generate -- -m "Add transaction notes"` |
| Refresh generated targets | `bazel run //:autofix` |
| Check migration history and schema | `bazel test //projects/budget_app/db:database.check` |
| Run Budget tests | `bazel test //projects/budget_app/...` |

A developer needs a working local Docker daemon for database operations. Ordinary builds, pure unit tests and compiling the app should work without a running daemon. Starting the application executable directly uses the connection supplied by the caller. Only the devserver provisions a persistent database.

## Bazel interface

The proposed generated definitions for Budget look like this.

```python
# projects/budget_app/db/BUILD.bazel
load("//bazel/postgres:defs.bzl", "postgres_database")

postgres_database(
    name = "database",
    models = ":models",
    migrations = "//projects/budget_app/db/migrations",
)
```

```python
# projects/budget_app/BUILD.bazel
load("//bazel/devserver:defs.bzl", "devserver")

devserver(
    name = "dev",
    app = ":BudgetApp",
    postgres = "//projects/budget_app/db:database",
)
```

```python
# projects/concord/BUILD.bazel
load("//bazel/devserver:defs.bzl", "devserver")

devserver(
    name = "dev",
    app = "//projects/concord/app:app_bin",
    postgres = "//projects/concord/db:database",
)
```

There is no URL variable option. The database target identifies the schema. The fully qualified dev target and canonical worktree path identify the persistent instance. Two dev targets using the same schema get independent volumes. Derive a readable database name from the project with a stable suffix where necessary.

### Database packaging

Both inputs to `postgres_database` are ordinary `py_library` targets. The models library exposes `Base.metadata` from a single entry module and imports all mapped classes. The migrations library contains the revision files and their Python dependencies. Each revision must remain usable when current application models change.

A small underlying rule returns `PostgresDatabaseInfo` with a private migration executable, its runfiles and the database label. Only three targets are public.

| Target | Behavior |
|---|---|
| `database` | Supplies the provider to devservers and test tooling |
| `database.generate` | Reconstructs the previous head in disposable Postgres and writes a candidate revision to the source tree |
| `database.check` | Runs the migration and schema verification test on disposable Postgres |

A Python library alone does not tell Alembic which module to import or which directory to scan. Generate an entry module import and a runfiles manifest of revision paths from the declared sources. Assemble the Alembic script directory in a temporary directory with the shared `env.py`, `script.py.mako` and revision files. Derive the output directory from the migrations label even when no files exist. Permit zero heads only for initial generation. Only generation writes back to the workspace, using `BUILD_WORKSPACE_DIRECTORY` and refusing to overwrite an existing revision.

Configure Alembic programmatically with an explicit SQLAlchemy connection. Generation and checking load model metadata. Upgrades should run from the committed history without importing application settings or starting a service. Keep credentials out of generated configuration, command arguments, logs and build actions.

### When a database is ready

Every managed database must reach the single Alembic head packaged with the current checkout before a consumer gets its URL. This runs on every devserver launch, including reuse of a running Postgres instance. A container startup hook alone misses new revisions when the database is already running.

1. Connect to the owned database, acquire the migration lock and read the current revision under that lock.
2. For an empty database or a known ancestor, apply pending committed revisions. At head, do no schema work. An empty history with no tables is valid when generating a first revision.
3. Verify the final revision before releasing the lock. On an unknown revision, divergent history, multiple heads or a failed upgrade, stop before launching the consumer. Preserve local data and report the conflicting revisions. Never automatically stamp, reset or downgrade.
4. For tests, do this once on each fresh template before cloning. Schema checks and generation intentionally start from empty and exercise the upgrade path themselves.

This is a guarantee of the managed development and test workflow. An external server restart does not run repository code. Direct app launches have no permission to change an arbitrary database supplied by the caller. Generating revision files remains an explicit developer action.

### Generation and review

1. Edit `db/models.py`. Run autofix first if the edit introduces a new module or dependency.
2. Run `database.generate`. It always creates a disposable cluster, upgrades it to the committed head and compares that schema with the new metadata. Ignore any ambient development URL.
3. Review the proposed upgrade and downgrade. Check renames, enum changes, defaults, backfills and destructive operations manually. Avoid empty revisions.
4. Run autofix, then `database.check`. Commit the models, revision and generated target changes together.

The check validates the revision graph and a single head, upgrades from empty, verifies a second upgrade leaves the revision unchanged and checks for remaining Alembic differences. Also test upgrades with representative existing rows for data migrations. Require downgrade tests only for migrations declared reversible. Autogeneration cannot prove that a data transformation preserved its meaning.

### Gazelle ownership

Extend Gazelle before adopting these targets. Generate the model and revision libraries, including an initially empty revisions package, from the database directory convention. Teach the generator how to identify the app and database for a dev target and how to associate integration tests with their database. Use explicit declarations where inference would be ambiguous. Keep the existing Swift app and test naming conventions. Verify a second autofix produces no diff and removing a declaration removes obsolete generated rules. The snippets above illustrate output, not manual BUILD edits.

## Runtime design

```text
devserver ──► Go supervisor ──► pinned Postgres on loopback
                    │
                    ├── DATABASE_URL ──► Alembic upgrade head
                    └── DATABASE_URL ──► application after successful upgrade

Python / Swift / Go tests ──► test helper ──► isolated database
                                  └───────► same migration executable
```

### Ownership and lifecycle

1. Bazel builds the selected application, shared OCI loader, supervisor and migration executable. Merge executable runfiles transitively. Resolve paths through runfiles and invoke subprocesses directly. Do not nest Bazel invocations.
2. Acquire an instance lock. Check Docker availability, load the digest-pinned image when needed and start a labeled container with a named data volume. Publish only on `127.0.0.1` and let Docker choose the host port. Read the mapping back from Docker.
3. Generate local credentials on first initialization and retain them in a user-only state directory keyed to the volume. Reuse them on restart. A missing credential for existing data or an incompatible Postgres major version must stop startup with recovery guidance. Never silently replace a volume.
4. Wait for an authenticated query against the selected database with a deadline. Supply a standard `postgresql://` URL with correctly encoded components to the migrator and app. Override any inherited `DATABASE_URL` for those child processes. A devserver must never migrate a database selected by a user's shell or home configuration.
5. Serialize upgrades per database using a database lock. If the history diverged or an upgrade fails, show the revision and sanitized diagnostics, stop the owned container and preserve the volume. Never automatically downgrade a developer's database.
6. Start the application in its own process group. Stream output, monitor both processes and propagate application failures. On interruption, terminate children with a bounded grace period, then remove only the owned container. Match ownership labels before recovering interrupted runs. Keep persistent data. No implicit reset.

On macOS the rules_apple launcher resolves the archive relative to its runfiles workspace. Launch it from that directory and supervise the shell and app together. Propagate macOS compatibility and CI filtering to the dev target. Verify launch, environment inheritance, shutdown and relaunch on a Mac.

Initially iBazel may restart the entire supervisor. The volume survives and migration checks run again. Keeping the container alive during a rebuild is a later optimization. Version one supervises a single application. A separate HTTP backend for Budget would require an additional service and readiness contract.

## Test loaders

Provide one implementation of database provisioning with small language adapters. A test target declares its database through Gazelle. The generator supplies the runner, migration executable, runfiles metadata and integration tags. Pure tests have no such dependencies.

| Language | Proposed API | Cleanup |
|---|---|---|
| Python | `database = self.enterContext(postgres_database())` | Standard unittest context management, compatible with FastAPITestCase |
| Swift | `try await withPostgresDatabase { database in … }` | Await disposal on success, error or cancellation |
| Go | `database := postgrestest.New(t)` | Register cleanup with `t.Cleanup` |

The helper returns a URL for explicit injection into the repository or application factory. Only a spawned application receives it through its child environment. Never change the parent process environment to switch databases between concurrent tests.

### Isolation and speed

- Locally, start an ephemeral cluster per integration test target. In CI, share one disposable cluster per job. Never derive test administration access from the application's `DATABASE_URL`.
- Start a helper per test process. Give it a unique run identifier and a private control channel. It creates a uniquely named template, applies committed migrations once and closes every template connection before cloning.
- For each test, clone a unique database and return a connection scoped to it. Restrict administrative credentials to provisioning. Keep template creation and cloning coordinated and bound concurrency to the runner's capacity.
- Close application pools before dropping each clone. On failure, report leaked connections and clean up only resources owned by this run. A parent exit or closed control channel triggers cleanup. Remove the disposable local container or let the CI job finalizer remove its cluster.
- Verify isolation by running two tests concurrently that insert the same unique value and commit. Verify both succeed, neither sees the other's rows and a third test starts clean.

A dedicated migration check starts from an empty database rather than a pre-migrated template. No test reads the user's JSON files, persistent development volume or personal database settings.

## CI contract

The existing hosted Ubuntu ARM64 job matches the current ARM64-only Postgres image in `MODULE.bazel`. Preserve portable Swift coverage on Linux and keep the macOS bundle outside normal Linux CI. Add multi-architecture image pins before advertising x86 support.

1. Check Docker availability and execute the shared loader on the hosted runner. Start a disposable instance and verify a real query. Fail the job on provisioning errors.
2. Keep Docker control outside ordinary CI test sandboxes. Pass only a path to a temporary restricted provisioning file to the integration tests. Make the file and loopback endpoint accessible to those local tests and verify the configuration on the hosted runner. Avoid sending credentials through Bazel flags, remote cache or build events.
3. Run the normal `bazel test --config=ci //...` suite with generated Postgres tests included. Mark database-dependent tests local and uncached. Scope any sandbox exception to the tests that require it. Preserve caching and isolation for the rest of the suite.
4. Exercise the local provisioning path in a separate smoke test without the CI provisioning file. Check startup, migration, query and cleanup. A missing Docker daemon or unreachable test server is a failure, never a SQLite fallback or skip.
5. Collect sanitized diagnostics on failure and remove the job container, credentials and temporary resources in an always-run cleanup step. Use no production secrets or persistent volumes.

Acceptance requires a real hosted ARM64 run showing the Python, portable Swift and migration tests executed. Add the Go adapter to that gate when it lands. Verify a second CI run still executes the database tests with BuildBuddy enabled. A macOS build and launcher smoke test remain separate checks.

## Application adoption

### Concord first

- Replace `CONCORD_DB_URL` with `DATABASE_URL` in settings, local setup instructions, test configuration and documentation. Keep `CONCORD_JWT_SECRET` application-specific. Use explicit settings aliases so the existing Pydantic prefix cannot turn the shared name into `CONCORD_DATABASE_URL`. Document the one-time local configuration rename. No compatibility alias.
- Move JWT configuration, engine and session construction out of module import and into application setup. Keep `Depends(get_db)` and inject a session factory. The ping test should have no database dependency. Add real Postgres tests for login, project ownership and transaction behavior.
- Reuse the existing models and three revisions. Preserve revision IDs and the version table. Check for drift before changing history and add a corrective revision if necessary. Replace the Concord-specific root Alembic configuration after validating the shared runner. Migrations must work without a JWT secret.
- A new dev volume starts empty. Provide explicit backup and restore guidance for users of the old manually launched container. Never delete, adopt or modify it automatically.

### Budget

Assume a direct Swift Postgres client for the first local desktop implementation. This keeps one application process. Validate a Bazel-compatible Swift driver and Linux support before committing to that path. If the app will be distributed to untrusted clients, put database access behind an authenticated service and keep database credentials there. The schema and provisioning contracts remain the same.

- Define categories, subcategories and transactions in SQLAlchemy. Preserve existing UUIDs, reference categories by ID, constrain subcategory ownership, use exact decimal amounts and timezone-aware timestamps. Decide currency precision and category deletion behavior before freezing the first migration.
- Separate the UI's observable state from an asynchronous repository interface. Construct the repository at the app boundary, manage the pool for the app lifetime and update UI state after a successful commit. Keep portable code independent of SwiftUI.
- Provide an explicit JSON import with a dry run. Read both files without changing them. Report duplicate names, unresolved references and amounts requiring rounding. Require resolution before writing. Import in one transaction, preserve IDs and make repeat imports safe. Compare row counts and totals by transaction type before switching over.
- Keep JSON fixtures and tests for import. Test persistence, category renames, constraints, decimal round trips and rollback against real Postgres. A missing URL must produce useful setup guidance and never silently switch storage.

Bookshelf currently uses SQLite. Leave it unchanged until there is a deliberate migration. Retire duplicate OCI wrappers only after their consumers have moved.

## Stacked PR plan

Read from bottom of the stack to top. PR 1 targets `master`. Each subsequent branch targets its immediate predecessor. Review only the delta from that predecessor. Land in order and recheck each new base. The numbers are planning boundaries, not a requirement to pad a small diff or combine unrelated work.

Aim for 300–350 changed lines including tests and generated files. If a boundary grows, extract a tested prerequisite below it before submission. Keep changes that must land atomically together. Every PR runs autofix, affected builds and tests, and the full required CI. The last column gives an additional check for that PR. No later PR may be needed to make an earlier one work.

### Shared runtime and CI

| PR | Deliverable | Proof before merge |
|---|---|---|
| 1 | Repository stack rules and this design | Review ownership, public API and rollout. No runtime changes. |
| 2 | Shared digest-pinned image loader and hosted ARM64 smoke check | Load, start, query and remove a disposable container. Existing loaders still work. |
| 3 | Go package for ephemeral Postgres lifecycle | Start two real instances with different loopback ports, authenticate and clean up on timeout. |
| 4 | CI provisioning command and job finalizer using that package | Run a real Bazel test against the provisioned cluster. Verify cleanup on failure and uncached execution. |
| 5 | Persistent instance package with worktree identity, credentials and ownership checks | Restart preserves rows. A second owner cannot take over the same volume. |

### Database tooling

| PR | Deliverable | Proof before merge |
|---|---|---|
| 6 | Shared Alembic environment and revision packaging library | Load an empty history and a fixture history from runfiles without importing Concord. |
| 7 | Locked upgrade and head verification | Test empty, behind, current, unknown and competing upgrades on real Postgres. |
| 8 | Schema comparison and candidate revision generation | Detect deliberate drift, generate into a temporary directory and verify the resulting upgrade. |
| 9 | Database provider and macro with private migrator and public generation and check commands | Exercise macro expansion in an isolated fixture. Verify no credentials appear in build actions. |
| 10 | Gazelle database generation and a runnable fixture | Generate twice with no diff. Generate a first revision, refresh the library and run the check. |

### First consumer and devserver

| PR | Deliverable | Proof before merge |
|---|---|---|
| 11 | Concord database definition alongside the existing migration entry point | Preserve revision IDs. Test fresh installation and reuse of a populated current-head fixture without JWT settings. Resolve any drift in its own reviewed migration before enabling the check. |
| 12 | Concord application factory and standard `DATABASE_URL` configuration | Test explicit connection injection and a database-free ping. Update the existing Alembic path and setup instructions in the same change. |
| 13 | Process supervisor package | Exercise a real child process, signal propagation, exit status and cleanup. |
| 14 | Devserver command composing the supervisor, persistent instance and upgrade gate | A fixture app only starts at head. A failed upgrade retains the volume and never starts the app. |
| 15 | Executable devserver rule and Gazelle support | Verify executable runfiles, generated labels, platform constraints and idempotent generation. |
| 16 | Wire Concord to `//projects/concord:dev` | Start twice, verify a persisted row and confirm an inherited URL cannot redirect migrations. Retire obsolete Concord setup only after parity. |

Concord revision `561b4ae1e7cd` adds a required owner without backfilling existing projects. Its downgrade drops the column from `posts` instead of `projects`. Before enabling automatic upgrades on older populated databases, block unsupported transitions and agree on an explicit ownership mapping. Do not infer owners or rely on that downgrade. Keep any historical repair separate from infrastructure adoption.

### Test loaders

| PR | Deliverable | Proof before merge |
|---|---|---|
| 17 | Template cloning and cleanup package | Commit identical unique values in concurrent clones and verify isolation. |
| 18 | Test helper process with local and CI provisioning modes | Exercise parent exit, leaked connections and cleanup without touching developer data. |
| 19 | Python context manager and generated test dependencies | Run real unittest cases through both normal and exceptional exits. |
| 20 | Concord API integration tests | Verify login, ownership and rollback against migrated Postgres. |
| 21 | Portable Swift test adapter and Swift Gazelle support | Run XCTest on Linux and macOS. Check cancellation and resource disposal. |
| 22 | Go testing adapter | Verify cleanup with parallel named tests using real databases. |

### Budget adoption

| PR | Deliverable | Proof before merge |
|---|---|---|
| 23 | Swift Postgres dependency support and minimal client | Build on Linux and macOS and query a fixture database. Split package resolution from the client if needed. |
| 24 | Budget models and first reviewed migration | Verify foreign keys, subcategory ownership, exact amounts and timestamps. |
| 25 | Async storage interface and existing JSON adapter | Keep current UI behavior and run isolated JSON round trips. |
| 26 | Postgres category repository | Verify rename and delete policy with referenced rows. |
| 27 | Postgres transaction repository | Verify decimal round trips, rollback and reload. |
| 28 | JSON import validation and dry run | Report ambiguous categories, missing references and rounding without writes. |
| 29 | Transactional importer | Rehearse failure, retry and repeat import with matching counts and totals. |
| 30 | Wire BudgetApp to the repository and devserver | Build and launch on macOS, restart, verify persistence and confirm the original JSON remains intact. |

PRs 23–30 assume direct Swift database access. Validate dependency feasibility before committing to that sequence. If package management requires substantial new infrastructure, split it into tested prerequisites and revise the estimate before implementation.
