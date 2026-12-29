"""Load single-image Docker archives by their immutable image ID."""

import json
import re
import tarfile
from pathlib import Path

from docker import DockerClient


class ImageLoader:
    def __init__(self, archive: Path) -> None:
        self.archive = archive
        with tarfile.open(archive, "r:") as image:
            manifest = image.extractfile("manifest.json")
            if manifest is None:
                raise ValueError("Missing image manifest")
            entries = json.load(manifest)
        if len(entries) != 1:
            raise ValueError("Expected a single-image Docker archive")
        match = re.fullmatch(r"blobs/sha256/([0-9a-f]{64})", entries[0]["Config"])
        if not match:
            raise ValueError("Invalid image config digest")
        self.image_id = f"sha256:{match[1]}"

    def load(self, client: DockerClient) -> None:
        with self.archive.open("rb") as archive:
            for event in client.api.load_image(archive):
                if "error" in event:
                    raise RuntimeError(event["error"])
