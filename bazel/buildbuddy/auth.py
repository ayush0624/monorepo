#!/usr/bin/env python3
"""Answer Bazel's credential requests before project dependencies are available."""

import json
import os
import shlex
import sys
from pathlib import Path
from urllib.parse import urlsplit


def read_api_key(path: Path) -> str:
    """Read only the BuildBuddy assignment without sourcing the shell file."""
    try:
        lines = path.read_text(encoding="utf-8").splitlines()
    except (OSError, UnicodeError):
        sys.exit(f"Cannot read {path}. Check the file and its permissions.")

    for line in lines:
        name, _, value = line.strip().removeprefix("export ").partition("=")
        if name.strip() != "BUILDBUDDY_API_KEY":
            continue

        try:
            (key,) = shlex.split(value, comments=True)
        except ValueError:
            break
        if key:
            return key

    sys.exit(f"Set BUILDBUDDY_API_KEY to a single nonempty value in {path}.")


def main() -> None:
    if sys.argv[1:] != ["get"]:
        sys.exit("Only the Bazel credential helper 'get' command is supported.")

    uri = urlsplit(json.load(sys.stdin)["uri"])
    if (
        uri.scheme not in {"grpcs", "https"}
        or uri.hostname != "ayushmonorepo.buildbuddy.io"
    ):
        sys.exit("Refusing credentials for an unexpected cache endpoint.")

    key = os.environ.get("BUILDBUDDY_API_KEY") or read_api_key(Path.home() / ".env")
    json.dump({"headers": {"x-buildbuddy-api-key": [key]}}, sys.stdout)


if __name__ == "__main__":
    main()
