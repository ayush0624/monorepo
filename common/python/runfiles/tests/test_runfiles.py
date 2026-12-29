import unittest

from common.python.runfiles import runfiles


class RunfilesTest(unittest.TestCase):
    def test_resolves_repository_path(self) -> None:
        source = runfiles.path("monorepo/common/python/runfiles/tests/test_runfiles.py")
        self.assertTrue(source.is_absolute())
        self.assertTrue(source.samefile(__file__))

    def test_reports_missing_file(self) -> None:
        with self.assertRaises(FileNotFoundError):
            runfiles.path("monorepo/common/python/runfiles/missing")

    def test_rejects_non_executable(self) -> None:
        with self.assertRaises(PermissionError):
            runfiles.command("monorepo/common/python/runfiles/tests/test_runfiles.py")
