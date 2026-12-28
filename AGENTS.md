# Repository instructions

- Use subagents where practical and show a todo list.
- Keep the repository owner's Git identity as the author. Never add Codex attribution, co-author trailers, or generated-by footers to commits or pull requests.

## Bazel target generation

Always use `bazel run //:autofix` to generate and update Bazel targets with Gazelle. Never manually create or edit targets without explicit user approval. Do not bypass generation with `gazelle:ignore`. If Gazelle cannot express a target, explain the limitation and ask for approval before adding it manually.

## Version control with git-spice

Use `gt st` for the branch graph and PR status. Use `gt gb NAME` to stack a branch or `gt gwt DIRECTORY BRANCH` to create a worktree from master. Inspect changes with `git status` and `git diff`. Stage new files explicitly before `gt gc "message"`, which also commits modified tracked files. Use `gt pr` for stack submission and `gt sync` from a clean worktree after merging. Use `gh` for GitHub checks and reviews.

## Dependency injection

In every language, pass dependencies explicitly at the application boundary. Prefer real implementations with isolated resources such as temporary directories and repositories in tests. Do not use mocks or patch global state to simulate dependencies.

## Code readability

Prioritize readability. Use descriptive names and keep public signatures easy to scan. When a nested Python callable annotation obscures a dependency's role, give it a named `Protocol` with a typed `__call__` method. Keep simple annotations inline.

## Repository Overview

This is a polyglot monorepo containing multiple personal projects, built with Bazel for multi-language support. The repository includes Python (FastAPI), Swift (macOS apps), and Go projects.

## Build System: Bazel

All projects use Bazel as the primary build system. Bazel is configured for Python 3.13, Go 1.22.2, and Swift/Apple platforms.

### BuildBuddy cache

Bazel uses the shared BuildBuddy cache by default. Set `BUILDBUDDY_API_KEY` in your environment or `~/.env` with a separate local key. Only use write keys on trusted checkouts. Use `bazel test --config=no-buildbuddy //...` without credentials. This disables both the cache and build event uploads but still permits dependency downloads. Build logs and results normally go to https://ayushmonorepo.buildbuddy.io.

CI uploads only from `master` through the protected `buildbuddy-write` environment. Same-repository PRs use a read-only key. Forks and jobs without keys use only the runner cache.

### Common Bazel Commands

**Building:**
```bash
# Build entire monorepo
bazel build //...

# Build specific project
bazel build //projects/concord/app:app_bin
bazel build //projects/budget_app:BudgetApp
bazel build //projects/bookshelf/main:main_bin

# Build a single target
bazel build //projects/concord/app/projects:projects
```

**Testing:**
```bash
# Linux ARM64 job
bazel test --config=ci -- //... -//projects/budget_app/...

# macOS job for Swift and shared build changes
bazel test --config=ci //projects/budget_app/...

# Run tests for specific project
bazel test //projects/concord/app/tests:all
bazel test //projects/budget_app/tests:DataStoreTests

# Run single test file
bazel test //projects/concord/app/tests:test_crud
```

**Code Quality:**
```bash
# Auto-fix formatting and linting (runs gazelle, ruff fix, and ruff format in parallel)
bazel run //:autofix

# Format Python code with ruff
bazel run //bazel/tools:ruff-format

# Fix Python linting issues with ruff
bazel run //bazel/tools:ruff-fix
```

**Dependency Management:**
```bash
# Update Python dependencies (after modifying bazel/python/packages.in)
bazel run //bazel/python:requirements.update
bazel run //bazel/python:gazelle_python_manifest.update

# Create or refresh the local virtual environment
bazel run //:sync_venv
```

## Python Development

### Python Dependencies

All Python dependencies are managed through `bazel/python/packages.in`. After modifying this file, run:
```bash
bazel run //bazel/python:requirements.update
bazel run //bazel/python:gazelle_python_manifest.update
```

List direct package names in `packages.in`, including any required extras. The first command uses Bazel's uv to resolve a universal PEP 751 lockfile at `bazel/python/pylock.toml`. The second refreshes Gazelle's import map from Pycross. Both `@pypi` and `//:create_venv` use the same lockfile.

In VS Code, choose **Tasks: Run Task** → **Python: Refresh virtual environment**. This runs `bazel run //:sync_venv`, which creates or updates `venv` and removes packages outside the lockfile. Select `venv/bin/python` as the interpreter if needed.

### Custom Python Macros

**alembic**: Custom macro for Alembic database migration targets
- Defined in `bazel/python/alembic.bzl`
- Automatically includes alembic.ini configuration
- Usage: `load("//bazel/python:defs.bzl", "alembic")`

### Running Python Applications

Python applications use `__main__.py` as entry points:
```bash
# Run Concord FastAPI app
bazel run //projects/concord/app:app_bin

# Run Bookshelf FastAPI app
bazel run //projects/bookshelf/main:main_bin
```

### Python Linting

Ruff is configured via `.ruff.toml` and integrated into Bazel builds. The linter runs automatically during builds and will fail on violations (configured via `--@aspect_rules_lint//lint:fail_on_violation`).

## Shared libraries

Put reusable libraries in `common/<language>/<package>/`. Keep build rules and bootstrap tools in `bazel/` and application-specific helpers under the owning project. Shared libraries should not depend on `projects/`.

### Python library layout

Use this layout for every Python library. Here `lib/` stands for the library's own directory, such as `common/python/fastapi/` or `projects/bookshelf/main/`.

```text
lib/
    *.py          # Production code
    testing/      # Reusable test cases, fakes, fixtures, and test helpers
    tests/        # Executable unittest suites (test_*.py)
```

Create subdirectories as needed. Give each directory its own Bazel package. Mark helper libraries in `testing/` with `testonly = True`. Production code must never depend on test support. Tests may import helpers from `testing/` and should not import other test suites. Keep generic test support in `common/python/testing/` and framework-specific support with its library.

## Project Structure

### Concord (Task Management Backend)

**Location:** `projects/concord/`

**Tech Stack:** FastAPI, SQLAlchemy, PostgreSQL, Alembic, JWT authentication

**Architecture:**
- `app/api.py`: Main FastAPI application with router registration
- `app/common/`: Shared utilities (database, config, auth, models)
  - `db.py`: Database session management
  - `config.py`: Environment-based configuration
  - `oath2.py`: JWT authentication (note: typo in filename, should be oauth2)
  - `utils.py`: Password hashing/verification
  - `models.py`: SQLAlchemy database models
- `app/projects/`: Project management routes and schemas
- `app/users/`: User management routes and schemas
- `db/alembic/`: Database migrations
- `app/tests/`: Concord test suite

**Database Migrations:**
```bash
# Run migrations
bazel run //projects/concord/db/alembic:bin -- upgrade head

# Create new migration
bazel run //projects/concord/db/alembic:bin -- revision --autogenerate -m "description"

# Rollback migration
bazel run //projects/concord/db/alembic:bin -- downgrade -1
```

**Environment Variables:**
- `CONCORD_DB_URL`: Database connection string
- `CONCORD_JWT_SECRET`: JWT signing secret

These are passed through Bazel via `.bazelrc`: `build --action_env=CONCORD_DB_URL`

**Key Features:**
- JWT-based authentication with OAuth2PasswordRequestForm
- SQLAlchemy ORM with relationship management
- User and project CRUD with ownership checks

### Bookshelf (Learning Project)

**Location:** `projects/bookshelf/`

**Tech Stack:** FastAPI, SQLAlchemy, SQLite

**Architecture:**
- `tutorial/`: FastAPI learning exercises
- `main/`: Main bookshelf application with CRUD operations
- `postgres/`: PostgreSQL integration examples
- `main/testing/`: Bookshelf test base and database setup
- `main/tests/`: Bookshelf test suite

**Purpose:** Learning FastAPI fundamentals and database patterns before building Concord.

### Budget App (macOS Application)

**Location:** `projects/budget_app/`

**Tech Stack:** SwiftUI, Bazel (rules_swift, rules_apple)

**Architecture:**
- `app/`: SwiftUI application code
  - Models: Transaction, Category
  - Views: SwiftUI views
  - Storage: JSON-based local persistence
- `resources/`: Application resources
- `tests/`: Unit tests

**Building and Running:**
```bash
# Build the app
bazel build //projects/budget_app:BudgetApp

# Run tests
bazel test //projects/budget_app/tests:DataStoreTests
```

**Data Storage:** Stores data in `~/.budget` directory as JSON files.

### Git CLI

Run `bazel run --config=brew //projects/git:install` to publish and install or upgrade `local/test/gt`. To publish only, append `-- --publish-only` and later run `brew upgrade local/test/gt`. The local tap only sees builds published on this machine.

Pin third-party host archives in `bazel/binaries.lock.json` and import their repositories with `use_repo(binaries, ...)` in `MODULE.bazel`. Use `common/go/runfiles` to resolve Bazel data dependencies in Go.

### LeetCode (Algorithm Practice)

**Location:** `projects/leetcode/`

Contains Python implementations of LeetCode problems with tests.

## Development Workflow

### Adding New Python Dependencies

1. Add package to `bazel/python/packages.in`
2. Run `bazel run //bazel/python:requirements.update`
3. Run `bazel run //bazel/python:gazelle_python_manifest.update`
4. Run `bazel run //:autofix` to update BUILD files
5. Include `packages.in`, `pylock.toml`, and `gazelle_python.yaml` in the change

### Go command-line tools

Use Cobra for all Go CLIs. Give each subcommand a struct with constructor-injected dependencies, preferably in its own package. Keep the root focused on composing commands. Keep command definitions and argument validation separate from the operations they invoke. Prefer invoking tools with explicit argument lists over shell scripts.

Keep `main.go` limited to wiring dependencies, calling the library entry point, and handling the exit code. Put command construction and behavior in a library and test it there. Never add `main_test.go`.

Prefer Testify suites (`github.com/stretchr/testify/suite`) with `SetupTest` for shared fixtures. Write individually named Go tests for each behavior. Do not use table-driven or matrix tests. Share setup through helpers marked with `t.Helper()`.

### Adding New Go Dependencies

1. Use the package in your Go code (unused imports will be removed automatically)
2. Install the package: `go get [package-name]`
3. Clean up dependencies: `go mod tidy`
4. Update Bazel module dependencies: `bazel mod tidy`

### Creating New Tests

Use standard-library `unittest` for all Python tests. Use `unittest.TestCase` assertions and `subTest` for table-driven cases. Do not use mocks, monkeypatching, or patch global state. Inject real collaborators such as temporary directories, isolated SQLite sessions, and FastAPI dependencies.

- Use plain `unittest.TestCase` for pure logic.
- Inherit `common.python.testing.base.TestCase` for `self.temp_dir()`.
- Inherit `common.python.fastapi.testing.base.FastAPITestCase` for `self.create_client(app, overrides=...)`. Enable `lifespan=True` only when startup and shutdown are safe in tests.
- Prefer project-specific bases for shared domain setup. For example, inherit `projects.bookshelf.main.testing.base.BookshelfTestCase` for an isolated SQLite database, `self.client`, and `self.create_book()`. Call `super().setUp()` and register cleanup immediately with `addCleanup` or `enterContext` so partial setup failures release resources.
- Name files `test_*.py` and run `bazel run //:autofix` to generate `pytest_test` targets through Gazelle. Keep test files free of runner entry points.
- Use pytest only as the Bazel runner for colored output, short tracebacks, and failure summaries. Keep test code independent of pytest fixtures, markers, and assertion helpers. Use `setUp`, `addCleanup`, and `subTest` from unittest.
- Run a subset with `bazel test //projects/bookshelf/main/tests:test_api --test_arg=-k --test_arg=ping`.

### Code Formatting

Always run before committing:
```bash
bazel run //:autofix
```

This runs gazelle (BUILD file generation), ruff fix (linting), and ruff format (formatting) in parallel.

### Bazel Configuration

**`.bazelrc` settings:**
- Go race detection enabled: `--@rules_go//go/config:race`
- Python linting with ruff: `--aspects=//bazel:lint.bzl%ruff`
- Test output on errors only: `test --test_output=errors`

**Module dependencies (MODULE.bazel):**
- rules_python (1.7.0) provides the Python toolchain and build rules
- rules_uv resolves Python dependencies and creates virtual environments
- rules_pycross imports the lockfile and supplies @pypi targets
- rules_go (0.55.1): Go toolchain
- rules_swift (3.4.1) + rules_apple (4.3.3): Swift/macOS toolchain
- gazelle (0.36.0): BUILD file generation
- rules_oci (2.2.6): Container image support (postgres image for local dev)
- aspect_rules_lint (1.9.1): Linting infrastructure

## Architecture Patterns

### FastAPI Projects (Concord, Bookshelf)

**Router Pattern:**
- Main app in `api.py` or `__main__.py`
- Feature routers in subdirectories (e.g., `projects/router.py`, `users/router.py`)
- Routers included via `app.include_router()`

**Database Session Management:**
- Database sessions managed via dependency injection: `db: Session = Depends(get_db)`
- Session factory in `common/db.py`
- Connection pooling handled by SQLAlchemy

**Authentication:**
- JWT tokens created via `create_access_token()` in `common/oath2.py`
- Password hashing with bcrypt via `common/utils.py`
- OAuth2 password flow for login endpoint

**Configuration:**
- Environment variables loaded via `common/config.py`
- Settings class pattern for type-safe configuration

### Bazel Build Patterns

**Python Targets:**
- Libraries: `py_library`
- Binaries: `py_binary`
- Tests use `pytest_test` from `//bazel/python:defs.bzl` to run standard-library `unittest` suites
- Dependencies use `@pypi//package_name` with underscores in place of hyphens.

**Multi-language Support:**
- Python toolchain: 3.13
- Go toolchain: 1.22.2
- Swift toolchain: configured for macOS 13.0+

## Database Management

### Alembic Migrations (Concord)

Configuration in `alembic.ini` at repository root:
- Script location: `projects/concord/db/alembic`
- Versions directory: `projects/concord/db/alembic/versions`

Migration workflow:
1. Modify SQLAlchemy models in `app/common/models.py`
2. Generate migration: `bazel run //projects/concord/db/alembic:bin -- revision --autogenerate -m "description"`
3. Review generated migration in `db/alembic/versions/`
4. Apply migration: `bazel run //projects/concord/db/alembic:bin -- upgrade head`

### PostgreSQL (Concord)

Uses OCI-pulled postgres image for local development:
- Image: `arm64v8/postgres`
- Configured in MODULE.bazel under `oci.pull`

Connection managed via `CONCORD_DB_URL` environment variable.

## Important Notes

- Always run `bazel run //:autofix` before committing to ensure code quality
- Python import paths follow Bazel workspace structure (e.g., `from projects.concord.app.common.db import get_db`)
- Tests run with race detection enabled for Go code
- Linting failures will fail the build
