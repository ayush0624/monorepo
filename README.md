# Personal Projects Monorepo

Welcome to my personal projects monorepo! This repository serves as a centralized location for all my personal projects and experiments.

## Structure

Each project is contained within its own directory and includes:
- Source code
- Project-specific README with detailed documentation
- Any necessary configuration files

## Navigation

Browse through the project directories to explore different projects. Each project has its own README file with:
- Project description
- Setup instructions
- Usage examples
- Technologies used

## Build and test

Use Bazelisk to run the version pinned in `.bazelversion` from the repository
root. Run `bazel run //:autofix` to regenerate BUILD files, then
`bazel test //...` on macOS or `bazel test --config=ci //...` on Linux. Add
`--config=no-buildbuddy` without BuildBuddy credentials.

CI runs Go, Python, and native Swift tests together on Ubuntu ARM64.
The [Budget App](projects/budget_app/README.md) builds locally with Xcode.
See the [Swift build guide](bazel/swift/README.md) for Gazelle conventions
and the optional Linux cross-build.

## Contributing

While this is primarily a personal repository, suggestions and feedback are welcome. Feel free to open an issue or submit a pull request.
