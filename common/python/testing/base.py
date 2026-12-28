"""Shared unittest helpers for tests that need real filesystem resources."""

import unittest
from pathlib import Path
from tempfile import TemporaryDirectory


class TestCase(unittest.TestCase):
    def temp_dir(self) -> Path:
        """Return a fresh directory cleaned up even if setUp or the test fails."""
        return Path(self.enterContext(TemporaryDirectory()))
