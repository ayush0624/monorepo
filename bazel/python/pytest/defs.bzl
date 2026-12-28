"""Run unittest suites with pytest reporting."""

load("@rules_python//python:defs.bzl", "py_test")

_RUNNER = "//bazel/python/pytest:wrapper.py"

def pytest_test(name, srcs, deps = [], args = [], **kwargs):
    """Collect only this target's test files and forward Bazel's test arguments."""
    py_test(
        name = name,
        srcs = [_RUNNER] + srcs,
        main = _RUNNER,
        args = ["$(location %s)" % src for src in srcs] + args,
        deps = deps + ([] if "@pypi//pytest" in deps else ["@pypi//pytest"]),
        **kwargs
    )
