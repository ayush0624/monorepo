# Swift builds

Run `bazel run //:autofix` from the repository root. The Swift Gazelle extension
uses these conventions.

- Each directory with production Swift files defines one module named after
  the directory. Use unique Swift module names. Imports of local modules
  become dependencies. SwiftUI modules target macOS.
- Each `*Tests.swift` file defines a separate `swift_test`. Keep tests of
  portable code independent of SwiftUI so they run on Linux and macOS.
- For a macOS app, export `resources/Info.plist` from its resources package.
  Set CFBundlePackageType to APPL, CFBundleName to the target name,
  CFBundleIdentifier to the bundle ID and LSMinimumSystemVersion to the
  deployment version. Place one Swift `@main` entry point under
  `app/<module>/`. Gazelle generates the project's `macos_application`.

On macOS use the selected Xcode and run
`bazel build //projects/budget_app:BudgetApp`. Ordinary builds and tests
do not fetch the cross-compilation SDK. Use `ibazel run //projects/budget_app:BudgetApp`
to rebuild and relaunch on source changes. On Linux, `bazel test --config=ci //...`
filters out targets tagged `macos-bundle` before Apple toolchain resolution.

## Cross-compiling from Linux

Use Ubuntu 24.04 on authorized Apple hardware with the
[Swift host dependencies](https://github.com/apple-cross-toolchain/rules_applecross/blob/0b2a8fe3a2cb78cbe0212cfa17fe4364f7566206/docs/consumers.md#the-linux-host).
Keep SDKs private. From a licensed Xcode 27.2 (27B52) archive, prepare the
SDK using the pinned upstream packaging tool. The example assumes the
builder can write to /opt/apple-sdks.

```sh
bazel run --config=no-buildbuddy @rules_applecross//tools:package_sdks -- \
  /path/to/Xcode_27.2.xip /opt/apple-sdks/apple-sdks-27.2.tar.gz
bazel build --config=applecross --config=no-buildbuddy --distdir=/opt/apple-sdks \
  //projects/budget_app:BudgetApp
```

Bazel checks the archive against the upstream SHA-256. The .invalid URL
in MODULE.bazel supplies the filename for `--distdir`. No SDK is hosted
there. The optional workflow uses this same directory on a dedicated
runner. Run the resulting app on a Mac.

## Updating rules_applecross

The root module applies the [upstream overrides](https://github.com/apple-cross-toolchain/rules_applecross/blob/0b2a8fe3a2cb78cbe0212cfa17fe4364f7566206/MODULE.bazel)
because Bazel ignores dependency overrides. When changing the pinned archive,
update its integrity and strip prefix, sync the upstream patches and LICENSE
in this directory's patches folder, and preserve their order in MODULE.bazel.
Check the Xcode and Swift pins together.
