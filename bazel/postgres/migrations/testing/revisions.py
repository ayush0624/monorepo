"""Resolve packaged revision fixtures without executing the migration modules."""

from pathlib import Path

from common.python.runfiles import runfiles


def create_records() -> Path:
    return runfiles.path("monorepo/bazel/postgres/migrations/testing/create_records.py")


def add_note() -> Path:
    return runfiles.path("monorepo/bazel/postgres/migrations/testing/add_note.py")
