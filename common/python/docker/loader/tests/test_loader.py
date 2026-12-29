from common.python.docker.loader.image import ImageLoader
from common.python.testing.base import TestCase


class ImageLoaderTest(TestCase):
    def setUp(self) -> None:
        super().setUp()
        directory = self.temp_dir()
        self.archive = directory / "image.tar"
        self.id_file = directory / "image.id"

    def test_reads_image_id_without_opening_archive(self) -> None:
        image_id = "sha256:" + "a" * 64
        self.id_file.write_text(f"{image_id}\n", encoding="utf-8")
        loader = ImageLoader(self.archive, self.id_file)
        self.assertEqual(loader.image_id, image_id)

    def test_missing_image_id_fails_at_construction(self) -> None:
        with self.assertRaises(FileNotFoundError) as raised:
            ImageLoader(self.archive, self.id_file)
        self.assertEqual(raised.exception.filename, str(self.id_file))
