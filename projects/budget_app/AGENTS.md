# Budget App

Run Bazel from the repository root. Use `bazel run //:autofix` to regenerate
the Swift libraries, tests, and macOS application after changing files,
imports, or bundle metadata. The generator lives in `bazel/swift/gazelle/`.
See [the Swift build guide](../../bazel/swift/README.md).

- Keep portable models and JSON persistence in `app/BudgetCore/`. Keep SwiftUI
  views and the single `@main` entry point in `app/BudgetUI/`.
- Keep assets in `resources/`. Set the app name, bundle identifier, and
  deployment version in `resources/Info.plist`. Gazelle reads them to
  generate the standard `macos_application` target.
- Use `tests/*Tests.swift` for native Swift tests. Import BudgetCore and use
  isolated temporary directories so tests never modify the user's
  `~/.budget` files.

For local development use `ibazel run //projects/budget_app:BudgetApp`
on macOS. The generated application target runs directly through
`rules_apple`. Use Ctrl+C to stop it.

Run `bazel test //projects/budget_app/tests/...` on Linux or macOS.
Regular Linux CI tests the portable code. For UI and packaging changes,
also run `bazel build //projects/budget_app:BudgetApp` on macOS with Xcode.
Only the optional Linux cross-build needs a private Apple SDK archive.
