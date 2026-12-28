"""Bazel entry point for unittest suites with pytest diagnostics."""

import sys

import pytest

if __name__ == "__main__":
    raise SystemExit(
        pytest.main(
            [
                "--color=yes",
                "--tb=short",
                "-ra",
                "-p",
                "no:cacheprovider",
                *sys.argv[1:],
            ]
        )
    )
