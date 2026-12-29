import io
import json
import tarfile
from pathlib import Path

from common.python.docker.loader.image import ImageLoader
from common.python.testing.base import TestCase


class ImageLoaderTest(TestCase):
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
        loader = ImageLoader(self.archive(f"blobs/sha256/{digest}"))
        self.assertEqual(loader.image_id, f"sha256:{digest}")

    def test_rejects_multiple_images(self) -> None:
        with self.assertRaisesRegex(ValueError, "single-image"):
            ImageLoader(self.archive("one", "two"))

    def test_rejects_invalid_digest(self) -> None:
        with self.assertRaisesRegex(ValueError, "digest"):
            ImageLoader(self.archive("blobs/sha256/invalid"))
