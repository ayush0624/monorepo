"""Common definitions for Python."""

load("@rules_python//python:defs.bzl", "py_library")
load("//bazel/python/pytest:defs.bzl", _pytest_test = "pytest_test")

pytest_test = _pytest_test

def _bundled_pip_library_impl(name, visibility, deps):
    py_library(
        name = name,
        deps = ["@pypi//" + name] + deps,
        visibility = visibility,
    )

bundled_pip_library = macro(
    doc = "Expose the same-named pip package with its extra runtime dependencies.",
    attrs = {
        "deps": attr.label_list(
            mandatory = True,
            doc = "Additional libraries loaded by the package at runtime.",
        ),
    },
    implementation = _bundled_pip_library_impl,
)
