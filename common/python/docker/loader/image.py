"""Load single-image Docker archives by their immutable image ID."""

from pathlib import Path

from docker import DockerClient


class ImageLoader:
    def __init__(self, archive: Path, id_file: Path) -> None:
        self.archive = archive
        self.image_id = id_file.read_text(encoding="utf-8").strip()

    def load(self, client: DockerClient) -> None:
        with self.archive.open("rb") as archive:
            for event in client.api.load_image(archive):
                if "error" in event:
                    raise RuntimeError(event["error"])
