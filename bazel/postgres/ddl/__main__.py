"""Write the schema for a models module packaged by postgres_database."""

from importlib import import_module
from pathlib import Path
import sys

from sqlalchemy.dialects import postgresql

from bazel.postgres.ddl.compiler import render


if __name__ == "__main__":
    module, output = sys.argv[1:]
    metadata = import_module(module).Base.metadata
    # Scripts run without bound parameters, so preserve literal percent signs.
    dialect = postgresql.dialect(paramstyle="named")
    Path(output).write_text(render(metadata, dialect), encoding="utf-8")
