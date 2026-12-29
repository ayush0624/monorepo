# Budget App

A macOS application for personal finance management built with SwiftUI and Bazel.

## Overview

Budget App is a desktop application that helps you track your expenses, categorize transactions, and generate financial reports. It provides a clean, intuitive interface for managing your personal finances.

## Features

- **Transaction Management**: Add, edit, and delete financial transactions
- **Category Organization**: Create custom categories with subcategories
- **Data Persistence**: All data is stored locally in JSON format
- **Reports**: Visualize your spending patterns (coming soon)

## Technical Details

### Architecture

- **UI Framework**: SwiftUI
- **Build System**: Bazel
- **Minimum macOS Version**: 13.0
- **Data Storage**: Local JSON files

### Project Structure

- `app/BudgetCore/` contains the portable models and JSON store.
- `app/BudgetUI/` contains the SwiftUI views and macOS entry point.
- `resources/Info.plist` supplies the bundle metadata used by Gazelle.
- `tests/` contains the native macOS and Linux tests.

## Development

Use Bazelisk from the repository root. Run `bazel run //:autofix` after
changing source files, imports, or app metadata. See the
[Swift build guide](../../bazel/swift/README.md) for cross-compilation.

### Run on macOS

Use the native launcher supplied by `rules_apple`. Run once with Bazel or
watch the app with [iBazel](https://github.com/bazelbuild/bazel-watcher).

```bash
bazel run //projects/budget_app:BudgetApp
ibazel run //projects/budget_app:BudgetApp
```

iBazel rebuilds and restarts the app after source changes. In-memory state
resets on restart. Press Ctrl+C to stop the app and watcher. The app uses
your local `~/.budget` data. It does not require a Postgres server.

### Test and build

Run the storage tests on Linux with Clang and Swift, or on macOS with Xcode.

```bash
bazel test //projects/budget_app/tests:DataStoreTests
```

Build the application on macOS with Xcode.

```bash
bazel build //projects/budget_app:BudgetApp
```

## Implementation Details

- **Data Storage**: The app stores all data in JSON files in the `~/.budget` directory
- **State Management**: Uses SwiftUI's `@StateObject` and `@ObservedObject` for reactive UI updates
- **Navigation**: Implements a sidebar-based navigation with a split view

## Future Enhancements

- Budgeting features
- Data import/export
- Advanced reporting and analytics
- Cloud synchronization
