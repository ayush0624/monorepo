# Repository instructions

Before editing, read any nested `AGENTS.md` files along the path from the repository root to each affected directory. Apply the most specific guidance. For CI, dependency updates, or build tooling, also read `bazel/AGENTS.md`.

- Use subagents where practical and show a todo list.
- Keep the repository owner's Git identity as the author. Never add Codex attribution, co-author trailers, or generated-by footers to commits or pull requests.

## Bazel target generation

Group Gazelle directives directly below the last `load()` statement and before the first target. If the file has no loads, put the directives at the top.

Always use `bazel run //:autofix` to generate and update Bazel targets with Gazelle. Never manually create or edit targets without explicit user approval. Do not bypass generation with `gazelle:ignore`. If Gazelle cannot express a target, explain the limitation and ask for approval before adding it manually.

Prefer a typed Starlark rule with explicit inputs, outputs, and tools over a `genrule` for custom build actions.

## Version control with git-spice

Use `gt st` for the branch graph and PR status. Use `gt gb NAME` to stack a branch or `gt gwt DIRECTORY BRANCH` to create a worktree from master. Inspect changes with `git status` and `git diff`. Stage new files explicitly before `gt gc "message"`, which also commits modified tracked files. Use `gt pr` for stack submission and `gt sync` from a clean worktree after merging. Use `gh` for GitHub checks and reviews.

## Stacked pull requests

- Keep each PR easy to review. Aim for about 300–350 changed lines and keep smaller changes small.
- Each PR must be a complete, logically cohesive unit. Include its tests and any required generated files.
- Every PR must pass CI and be mergeable into `master` once its predecessors land. Never rely on a later PR to fix an earlier one.
- Prefer introducing a new package with its tests lower in the stack, then wiring it into consumers in a later PR higher in the stack.

## Dependency injection

Use classes when they make ownership, state, or cleanup clearer. Callers can instantiate classes directly. Avoid forcing a functional API or hiding instances behind module-level aliases.

In every language, pass dependencies explicitly at the application boundary. Prefer real implementations with isolated resources such as temporary directories and repositories in tests. Do not use mocks or patch global state to simulate dependencies.

## Code readability

Prioritize readability. Use descriptive names and keep public signatures easy to scan. When a nested Python callable annotation obscures a dependency's role, give it a named `Protocol` with a typed `__call__` method. Keep simple annotations inline.

## Build and test

Use Bazel from the repository root. Run `bazel run //:autofix` before committing, then test and build affected targets. Use `bazel test //...` and `bazel build //...` for full checks on macOS. Without BuildBuddy credentials, add `--config=no-buildbuddy`. Go race detection and Ruff lint checks are enabled by default.

## Package layout

Never use `internal/` directories in this repository. Place each named package directly under its owner, such as `bazel/homebrew/gazelle/directives`. Use Bazel visibility to control access.

## Devservers

Use `ibazel run --config=dev //path/to/project:dev` for watched development. The config enables per-service reloads in `rules_itest` so editing one app leaves unrelated services and Postgres running. Use `bazel run //path/to/project:dev` for a single launch. Keep `--config=dev` off ordinary builds and tests.

## Shared libraries

Put reusable libraries in `common/<language>/<package>/`. Keep build rules and bootstrap tools in `bazel/` and application-specific helpers under the owning project. Shared libraries should not depend on `projects/`.

## Python

- In production code and tests, keep imports at module scope. Do not nest imports or define functions inside other functions or methods. Use module-level functions or methods for callbacks and test helpers. Pass dependencies explicitly through parameters or constructors.
- Use Bazel namespace packages. Put library code in named Python modules and import those modules directly. Do not add `__init__.py` files or use them to re-export APIs.
- Put production modules at the library root, reusable test support in `testing/`, and `test_*.py` suites in `tests/`. Give each directory a Bazel package. Mark test support test-only. Production must never depend on test support. Do not import other test suites.
- Follow workspace import paths. Use `__main__.py` for apps. Add direct package names and extras to `bazel/python/packages.in` and follow `bazel/AGENTS.md` to refresh the lockfile and Gazelle manifest. Include all three files. Refresh the virtual environment with `bazel run //:sync_venv`.
- Write standard-library `unittest` suites with TestCase assertions and `subTest`. Gazelle generates `pytest_test` targets. Use pytest only as the runner. Avoid pytest fixtures, markers, assertion helpers, and runner entry points.
- Use `unittest.TestCase` for pure logic, `common.python.testing.base.TestCase` for `self.temp_dir()`, and `common.python.fastapi.testing.base.FastAPITestCase` for `self.create_client(app, overrides=...)`. Enable lifespan only when safe. Prefer project-specific bases for domain setup. Call `super().setUp()` and register cleanup immediately with `addCleanup` or `enterContext`.

## Go

- Prefer small, consumer-defined interfaces for injected dependencies over function fields. Pass implementations through constructors and wire concrete dependencies at the application boundary.
- Define named struct types at package scope in the package that owns their behavior. Keep related types together, including nested configuration and response types. Do not declare structs inside functions or use anonymous nested structs.
- Use Cobra. Register commands directly in `main.go`, keeping it limited to dependency wiring, execution, and exit handling. Give subcommands constructor-injected structs, preferably in separate packages. Separate argument validation from operations. Pass explicit argument lists to subprocesses.
- Declare runtime data with `# gazelle:data :TARGET FILE` in the consuming package and run autofix. Resolve templates and other data with `runfiles.Path("monorepo/path/to/file")` from `common/go/runfiles`. Use `runfiles.Binary` for executables. Avoid `//go:embed` and working-directory-relative lookups.
- Keep tests in the package that owns the behavior. Give each package its own tests and avoid duplicating coverage across packages.
- Test library behavior with individually named tests. Prefer Testify suites with `SetupTest` and mark helpers with `t.Helper()`. No `main_test.go`, table-driven tests, or matrix tests.
- For dependency changes, import the package, run `go get` for it, then `go mod tidy`, `bazel mod tidy`, and autofix.

## Swift

- Put shared Swift files directly in `common/swift/<Module>/` and each `*Tests.swift` suite in `<Module>/Tests/`. Use unique module names. Gazelle marks libraries ending in `Testing` as test-only.
- Declare direct SwiftPM dependencies in `bazel/swift/Package.swift`. From the repository root, run `bazel run @swift_package//:resolve`, then `bazel mod tidy` and `bazel run //:autofix`. Include `Package.resolved`, the Bazel module and lockfile changes, and generated BUILD changes together.
- Import modules in Swift. Gazelle resolves local libraries, BazelRunfiles, and direct SwiftPM products automatically. Use `# gazelle:resolve swift MODULE LABEL` only to disambiguate products. Keep shared XCTest settings in `bazel/swift/defs.bzl`.
