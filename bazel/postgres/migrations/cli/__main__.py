"""Run the operation packaged by postgres_database for this database."""

import argparse
from importlib import import_module
import json
import os
import sys

from bazel.postgres.migrations.controller import MigrationController
from bazel.postgres.migrations.schema.manager import SchemaManager
from common.python.runfiles import runfiles


def main(command: str, manifest: str) -> None:
    parser = argparse.ArgumentParser(description=f"Postgres database {command}")
    if command == "generate":
        parser.add_argument("-m", "--message", required=True)
    elif command == "check":
        parser.add_argument("schema")
    elif command != "upgrade":
        parser.error(f"Unknown migration command: {command}")
    args = parser.parse_args()

    database = json.loads(runfiles.path(manifest).read_text(encoding="utf-8"))
    revisions = [runfiles.path(path) for path in database["revisions"]]
    if command == "upgrade":
        with MigrationController.connect(
            os.environ.get("DATABASE_URL", "")
        ) as controller:
            controller.upgrade(revisions)
        return

    metadata = import_module(database["models"]).Base.metadata
    if command == "check":
        SchemaManager.from_local_env(metadata, revisions).check(
            schema=runfiles.path(args.schema)
        )
        return

    output = SchemaManager.output_directory(
        os.environ.get("BUILD_WORKSPACE_DIRECTORY", ""), database["migrations"]
    )
    candidate = SchemaManager.from_local_env(metadata, revisions).generate(
        output, message=args.message
    )
    print(f"Created {candidate}" if candidate else "No schema changes detected.")


if __name__ == "__main__":
    command, manifest = sys._xoptions["postgres"].split(":", 1)
    main(command, manifest)
