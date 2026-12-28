"""Common definitions for Python."""

load("//bazel/python:alembic.bzl", _alembic = "alembic")
load("//bazel/python/pytest:defs.bzl", _pytest_test = "pytest_test")

alembic = _alembic
pytest_test = _pytest_test
