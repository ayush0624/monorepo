"""Compare SQLAlchemy models with committed migrations on disposable Postgres."""

from collections.abc import Iterable, Iterator
from contextlib import closing, contextmanager
from pathlib import Path
from typing import Self

from alembic import command
from alembic.operations.ops import MigrationScript
from alembic.runtime.migration import MigrationContext
from alembic.script import Script
import docker
import sqlalchemy as sa

from bazel.postgres.migrations import errors
from bazel.postgres.migrations.controller import MigrationController
from common.python.postgres.db.database import database
from common.python.postgres.runtime import Postgres


class SchemaManager:
    """Reconstruct the declared history on a fresh database for each operation."""

    def __init__(
        self, endpoint: str, metadata: sa.MetaData, revisions: Iterable[Path]
    ) -> None:
        self._endpoint = endpoint
        self._metadata = metadata
        self._revisions = tuple(revisions)

    @classmethod
    def from_local_env(cls, metadata: sa.MetaData, revisions: Iterable[Path]) -> Self:
        """Resolve the shared server once for this schema command."""
        with closing(docker.from_env()) as client:
            endpoint = Postgres.from_local_env(client).shared("migrations")
        return cls(endpoint, metadata, revisions)

    def check(self, *, schema: Path | None = None) -> str:
        """Verify repeatable upgrades and fail on remaining model differences."""
        with self._controller() as controller:
            head = controller.upgrade(self._revisions)
            second = controller.upgrade(self._revisions)
            if second != head:
                raise errors.MigrationExecutionError(
                    f"Second upgrade changed head from {head} to {second}"
                )
            with controller.config(self._revisions) as config:
                command.check(config)
        if schema is not None:
            # Check both installations against the same metadata. SQL snapshots
            # have no Alembic version table, so use an empty revision graph.
            with (
                self._controller(schema) as controller,
                controller.config([]) as config,
            ):
                command.check(config)
        return head

    def generate(self, output_dir: Path, *, message: str) -> Path | None:
        """Write one candidate revision for review, or nothing if models match."""
        with self._controller() as controller:
            if self._revisions:
                controller.upgrade(self._revisions)
            with controller.config(self._revisions) as config:
                script = command.revision(
                    config,
                    message=message,
                    autogenerate=True,
                    process_revision_directives=self._skip_empty_revision,
                )
                if not script:
                    return None
                if not isinstance(script, Script):
                    raise errors.MigrationExecutionError(
                        "Expected a single candidate revision"
                    )
                return self._publish(Path(script.path), output_dir)

    @contextmanager
    def _controller(self, schema: Path | None = None) -> Iterator[MigrationController]:
        with (
            database(self._endpoint, schema=schema) as url,
            MigrationController.connect(url, metadata=self._metadata) as controller,
        ):
            yield controller

    @staticmethod
    def output_directory(workspace: str, package: str) -> Path:
        """Validate the generation destination before starting Postgres."""
        if not Path(workspace).is_absolute():
            raise errors.InvalidOutputDirectory(
                "Run generation with bazel run to set BUILD_WORKSPACE_DIRECTORY"
            )
        root = Path(workspace).resolve(strict=True)
        relative = Path(package)
        output = (root / relative).resolve()
        if (
            relative.is_absolute()
            or ".." in relative.parts
            or not output.is_relative_to(root)
        ):
            raise errors.InvalidOutputDirectory(
                "Migration package must be inside the workspace"
            )
        return output

    @staticmethod
    def _skip_empty_revision(
        context: MigrationContext, revision: object, directives: list[MigrationScript]
    ) -> None:
        """Alembic calls this hook before rendering the candidate revision."""
        if all(
            ops.is_empty() for script in directives for ops in script.upgrade_ops_list
        ):
            directives.clear()

    @staticmethod
    def _publish(source: Path, output_dir: Path) -> Path:
        content = source.read_bytes()
        output_dir.mkdir(parents=True, exist_ok=True)
        destination = output_dir / source.name
        with destination.open("xb") as file:
            file.write(content)
        return destination
