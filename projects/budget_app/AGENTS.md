# Budget App

Build the SwiftUI app on macOS with `bazel build //projects/budget_app:BudgetApp`. Run `bazel test //projects/budget_app/tests:DataStoreTests`.

Keep models, views, and JSON persistence in `app/`, bundled assets in `resources/`, and tests in `tests/`. Use isolated test data so tests never modify the user's `~/.budget` files.
