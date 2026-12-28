"""Publish executable targets to the machine-local Homebrew test tap."""

load("@bazel_skylib//rules:native_binary.bzl", "native_binary")

def brew_install(name, binary, formula, runfiles = {}, **kwargs):
    """Create a bazel run target. runfiles maps logical runfile paths to binaries."""
    binaries = {formula: binary}
    for filename, label in runfiles.items():
        if filename in binaries:
            fail("Duplicate installed binary: " + filename)
        binaries[filename] = label

    native_binary(
        name = name,
        src = "//bazel/homebrew:homebrew",
        data = binaries.values(),
        args = [formula] + [
            "%s=$(rootpath %s)" % (filename, label)
            for filename, label in binaries.items()
        ],
        **kwargs
    )
