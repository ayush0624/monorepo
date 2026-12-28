import json
import subprocess
import sys

from bazel.buildbuddy import auth
from common.python.testing.base import TestCase


class BuildBuddyAuthTest(TestCase):
    def setUp(self):
        super().setUp()
        self.home = self.temp_dir()
        self.env_file = self.home / ".env"

    def invoke(
        self, uri="grpcs://ayushmonorepo.buildbuddy.io", *, command="get", key=None
    ):
        """Exercise the actual Bazel protocol with an isolated home and environment."""
        env = {"HOME": str(self.home)}
        if key is not None:
            env["BUILDBUDDY_API_KEY"] = key
        return subprocess.run(
            [sys.executable, auth.__file__, command],
            input=json.dumps({"uri": uri}),
            text=True,
            capture_output=True,
            env=env,
            timeout=10,
        )

    def test_reads_only_the_requested_assignment(self):
        for assignment in [
            "BUILDBUDDY_API_KEY=test-key",
            'export BUILDBUDDY_API_KEY="test-key" # local',
            " BUILDBUDDY_API_KEY = 'test-key' ",
        ]:
            with self.subTest(assignment=assignment):
                self.env_file.write_text(
                    f"# BUILDBUDDY_API_KEY=ignored\nOTHER_KEY=other\n{assignment}\n"
                )
                self.assertEqual(auth.read_api_key(self.env_file), "test-key")

    def test_invalid_key_is_not_disclosed(self):
        for value in ["", '""', "'unterminated", "two words"]:
            with self.subTest(value=value):
                self.env_file.write_text(f"BUILDBUDDY_API_KEY={value}")
                with self.assertRaises(SystemExit) as error:
                    auth.read_api_key(self.env_file)
                self.assertEqual(
                    str(error.exception),
                    f"Set BUILDBUDDY_API_KEY to a single nonempty value in {self.env_file}.",
                )

    def test_missing_file(self):
        with self.assertRaisesRegex(SystemExit, "Cannot read"):
            auth.read_api_key(self.env_file)

    def test_credential_response(self):
        self.env_file.write_text("BUILDBUDDY_API_KEY=file-key")
        for scheme in ("https", "grpcs"):
            for key in (None, "", "ci-key"):
                with self.subTest(scheme=scheme, key=key):
                    result = self.invoke(
                        f"{scheme}://ayushmonorepo.buildbuddy.io", key=key
                    )
                    self.assertEqual(result.returncode, 0, result.stderr)
                    self.assertEqual(
                        json.loads(result.stdout),
                        {"headers": {"x-buildbuddy-api-key": [key or "file-key"]}},
                    )

    def test_rejects_untrusted_endpoint(self):
        for uri in [
            "http://ayushmonorepo.buildbuddy.io",
            "grpc://ayushmonorepo.buildbuddy.io",
            "https://ayushmonorepo.buildbuddy.io.example.com",
            "https://ayushmonorepo.buildbuddy.io@example.com",
        ]:
            with self.subTest(uri=uri):
                result = self.invoke(uri, key="private-key")
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(result.stdout, "")
                self.assertIn("unexpected cache endpoint", result.stderr)
                self.assertNotIn("private-key", result.stderr)

    def test_rejects_unsupported_command(self):
        result = self.invoke(command="store")
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(result.stdout, "")
        self.assertIn("Only the Bazel credential helper", result.stderr)
