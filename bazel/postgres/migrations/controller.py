"""Assemble an isolated Alembic script directory from declared revision runfiles."""

from collections.abc import Iterable, Iterator
from contextlib import AbstractContextManager, contextmanager
from pathlib import Path
from shutil import copyfile
from tempfile import TemporaryDirectory
from typing import Protocol

from alembic import command
from alembic.config import Config
from alembic.runtime.migration import MigrationContext
from alembic.script import ScriptDirectory
from sqlalchemy import Connection, MetaData, inspect, text


class Environment(Protocol):
    """The subset of Alembic's context proxy used by the environment."""

    def configure(
        self, *, connection: Connection, target_metadata: MetaData | None
    ) -> None: ...

    def begin_transaction(self) -> AbstractContextManager[object]: ...

    def run_migrations(self) -> None: ...


class MigrationController:
    """Run Alembic commands on a caller-owned connection and optional schema."""

    def __init__(
        self, connection: Connection, *, metadata: MetaData | None = None
    ) -> None:
        self._connection = connection
        self._metadata = metadata

    def upgrade(self, revisions: Iterable[Path]) -> str:
        """Upgrade on an idle connection, committing only after verifying the head."""
        with self.config(revisions) as config:
            scripts = ScriptDirectory.from_config(config)
            heads = scripts.get_heads()
            if len(heads) != 1:
                raise ValueError(f"Expected one migration head, found {heads}")
            head = heads[0]
            with self._connection.begin():
                # Transaction-level advisory locks are scoped to this database.
                self._connection.execute(
                    text("SELECT pg_advisory_xact_lock(hashtext('monorepo.alembic'))")
                )
                context = MigrationContext.configure(self._connection)
                current = context.get_current_heads()
                if current == (head,):
                    return head
                if not current:
                    tables = set(inspect(self._connection).get_table_names()) - {
                        "alembic_version"
                    }
                    if tables:
                        raise ValueError(
                            f"Unversioned database contains tables: {sorted(tables)}"
                        )
                elif len(current) != 1 or current[0] not in {
                    revision.revision for revision in scripts.walk_revisions()
                }:
                    raise ValueError(
                        f"Cannot upgrade database revisions {current} to {head}"
                    )

                command.upgrade(config, head)
                applied = context.get_current_heads()
                if applied != (head,):
                    raise RuntimeError(f"Expected revision {head}, found {applied}")
                return head

    def run(self, context: Environment) -> None:
        """Configure the active Alembic command without opening a second connection."""
        context.configure(connection=self._connection, target_metadata=self._metadata)
        with context.begin_transaction():
            context.run_migrations()

    @contextmanager
    def config(self, revisions: Iterable[Path]) -> Iterator[Config]:
        """Package only the resolved revision runfiles for the lifetime of the command."""
        config = Config(attributes={"controller": self})
        with TemporaryDirectory(prefix="alembic-") as directory:
            root = Path(directory)
            self._copy_revisions(revisions, root / "versions")
            # Alembic loads env.py inside its active command context.
            (root / "env.py").write_text(
                "from alembic import context\n"
                'context.config.attributes["controller"].run(context)\n',
                encoding="utf-8",
            )
            template = (
                Path(config.get_template_directory()) / "generic" / "script.py.mako"
            )
            copyfile(template, root / "script.py.mako")
            # Alembic uses ConfigParser interpolation even for filesystem paths.
            config.set_main_option("script_location", directory.replace("%", "%%"))
            yield config

    @staticmethod
    def _copy_revisions(revisions: Iterable[Path], versions: Path) -> None:
        versions.mkdir()
        for source in revisions:
            destination = versions / source.name
            if source.suffix != ".py" or source.name == "__init__.py":
                raise ValueError(f"Expected a Python revision file, got {source}")
            if destination.exists():
                raise ValueError(f"Duplicate revision filename {source.name}")
            copyfile(source, destination)
