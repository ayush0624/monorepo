"""Start or reuse named, locally packaged Docker containers."""

import time

from docker import DockerClient
from docker.errors import APIError, ImageNotFound, NotFound
from docker.models.containers import Container

from common.python.docker.loader.image import ImageLoader


class Runtime:
    def __init__(self, client: DockerClient, image: ImageLoader) -> None:
        self._client = client
        self._image = image

    @property
    def image_id(self) -> str:
        return self._image.image_id

    def shared(
        self,
        *,
        name: str,
        labels: dict[str, str],
        environment: dict[str, str],
        port: str,
    ) -> Container:
        """Only reuse matching containers. Docker arbitrates concurrent creates."""
        if not name or not labels:
            raise ValueError("A shared container requires a name and ownership labels")
        try:
            container = self._client.containers.get(name)
        except NotFound:
            try:
                container = self._create(name, labels, environment, port)
            except APIError as error:
                if error.status_code != 409:
                    raise
                container = self._wait_for_container(name)

        if (
            container.attrs["Image"] != self.image_id
            or not labels.items() <= container.labels.items()
        ):
            raise RuntimeError(f"Unexpected image or ownership labels for {name}")
        if container.status != "running":
            container.start()
            container.reload()

        deadline = time.monotonic() + 10
        while not container.ports.get(port):
            if time.monotonic() >= deadline:
                raise TimeoutError(f"Waiting for port {port} on {name}")
            time.sleep(0.1)
            container.reload()
        return container

    def _wait_for_container(self, name: str) -> Container:
        # Docker can reserve the name before the winning create is inspectable.
        deadline = time.monotonic() + 10
        while True:
            try:
                return self._client.containers.get(name)
            except NotFound:
                if time.monotonic() >= deadline:
                    raise TimeoutError(
                        f"Waiting for Docker to publish {name}"
                    ) from None
                time.sleep(0.1)

    def _create(
        self, name: str, labels: dict[str, str], environment: dict[str, str], port: str
    ) -> Container:
        try:
            self._client.images.get(self.image_id)
        except ImageNotFound:
            self._image.load(self._client)
        return self._client.containers.create(
            self.image_id,
            name=name,
            labels=labels,
            environment=environment,
            ports={port: ("127.0.0.1", None)},
            auto_remove=True,
            detach=True,
        )
