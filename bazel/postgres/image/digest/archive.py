"""Read the Docker image ID from a single-image Docker archive."""

import json
import re
import tarfile
from pathlib import Path


def image_id(archive: Path) -> str:
    # Docker identifies images by their config digest, not the OCI manifest digest.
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
    return f"sha256:{match[1]}"
