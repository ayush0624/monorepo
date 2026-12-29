import io
import json
import tarfile
from pathlib import Path

from bazel.postgres.image.digest.archive import image_id
from common.python.testing.base import TestCase


class ImageIDTest(TestCase):
    def archive(self, *configs: str) -> Path:
        path = self.temp_dir() / "image.tar"
        manifest = json.dumps([{"Config": config} for config in configs]).encode()
        with tarfile.open(path, "w") as archive:
            entry = tarfile.TarInfo("manifest.json")
            entry.size = len(manifest)
            archive.addfile(entry, io.BytesIO(manifest))
        return path

    def test_reads_config_digest(self) -> None:
        digest = "a" * 64
        actual = image_id(self.archive(f"blobs/sha256/{digest}"))
        self.assertEqual(actual, f"sha256:{digest}")

    def test_rejects_multiple_images(self) -> None:
        with self.assertRaisesRegex(ValueError, "single-image"):
            image_id(self.archive("one", "two"))

    def test_rejects_invalid_digest(self) -> None:
        with self.assertRaisesRegex(ValueError, "digest"):
            image_id(self.archive("blobs/sha256/invalid"))
