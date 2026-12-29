"""Write the Docker image ID for a rules_oci tarball."""

import sys
from pathlib import Path

from bazel.postgres.image.digest.archive import image_id


if __name__ == "__main__":
    archive, output = sys.argv[1:]
    Path(output).write_text(image_id(Path(archive)) + "\n", encoding="ascii")
