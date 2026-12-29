"""Resolve runfile paths and executable arguments for Bazel-built programs."""

import os
from pathlib import Path

from python.runfiles import runfiles


def path(name: str) -> Path:
    """Resolve an apparent repository path such as monorepo/project/data.json."""
    files = runfiles.Create()
    if files is None:
        raise RuntimeError("Bazel runfiles are unavailable")
    location = files.Rlocation(name)
    if location is None:
        raise FileNotFoundError(name)
    result = Path(location).absolute()
    # Directory-based runfiles also return paths for missing entries.
    result.stat()
    return result


def command(name: str, *args: str) -> list[str]:
    """Prepare arguments for subprocess.run or Popen without starting a process."""
    executable = path(name)
    if not executable.is_file() or not os.access(executable, os.X_OK):
        raise PermissionError(f"Not executable: {executable}")
    return [str(executable), *args]
