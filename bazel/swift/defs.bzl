"""Shared Swift test settings."""

load("@build_bazel_rules_swift//swift:swift.bzl", _swift_test = "swift_test")

# rules_swift 4.2.2 looks up XCTest through xcode-select symlinks that
# can be absent on default Xcode installations. Use Bazel's active Xcode.
_XCODE_RPATH = "-Wl,-rpath,__BAZEL_XCODE_DEVELOPER_DIR__/Platforms/MacOSX.platform/Developer/"

def swift_test(name, linkopts = [], **kwargs):
    """Run a Swift test with the active Xcode's XCTest libraries on macOS."""
    _swift_test(
        name = name,
        linkopts = linkopts + select({
            "@platforms//os:macos": [
                _XCODE_RPATH + "usr/lib",
                _XCODE_RPATH + "Library/Frameworks",
                _XCODE_RPATH + "Library/PrivateFrameworks",
            ],
            "//conditions:default": [],
        }),
        **kwargs
    )
