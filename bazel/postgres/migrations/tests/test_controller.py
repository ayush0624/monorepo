import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from threading import Barrier

from alembic.runtime.migration import MigrationContext
from alembic.script import ScriptDirectory
import psycopg2
import sqlalchemy as sa

from bazel.postgres.migrations import errors
from bazel.postgres.migrations.controller import MigrationController
from bazel.postgres.migrations.testing import revisions
from common.python.postgres.testing.loader import postgres_database


class MigrationControllerTest(unittest.TestCase):
    def setUp(self) -> None:
        super().setUp()
        self.connection = self.open_connection()
        self.controller = MigrationController(self.connection)
        self.revision = revisions.create_records()
        self.history = [self.revision, revisions.add_note()]

    def open_connection(self) -> sa.Connection:
        url = self.enterContext(postgres_database())
        engine = sa.create_engine(
            sa.make_url(url).set(drivername="postgresql+psycopg2"), module=psycopg2
        )
        self.addCleanup(engine.dispose)
        return self.enterContext(engine.connect())

    def test_empty_history_includes_a_working_revision_template(self) -> None:
        with self.controller.config([]) as config:
            scripts = ScriptDirectory.from_config(config)
            self.assertEqual(scripts.get_heads(), [])
            first = scripts.generate_revision("001", "create records")
            self.assertIsNone(first.down_revision)
            self.assertEqual(scripts.get_heads(), ["001"])

        self.assertFalse(Path(scripts.dir).exists())

    def test_packaged_revision_runs_on_the_supplied_connection(self) -> None:
        with self.controller.config([self.revision]) as config:
            scripts = ScriptDirectory.from_config(config)
            packaged = Path(scripts.dir) / "versions" / self.revision.name
            self.assertEqual(packaged.read_bytes(), self.revision.read_bytes())
            self.assertEqual(scripts.get_heads(), ["001"])
            self.assertIsNone(config.get_main_option("sqlalchemy.url"))
        self.assertEqual(self.controller.upgrade([self.revision]), "001")

        context = MigrationContext.configure(self.connection)
        self.assertEqual(context.get_current_heads(), ("001",))
        schema = sa.inspect(self.connection)
        self.assertCountEqual(schema.get_table_names(), ["records", "alembic_version"])
        (column,) = schema.get_columns("records")
        self.assertEqual(column["name"], "id")
        self.assertIsInstance(column["type"], sa.Integer)
        self.assertFalse(column["nullable"])
        self.assertEqual(column["default"], "nextval('records_id_seq'::regclass)")
        self.assertEqual(
            schema.get_pk_constraint("records")["constrained_columns"], ["id"]
        )

    def test_controllers_keep_connections_isolated(self) -> None:
        other_connection = self.open_connection()
        other = MigrationController(other_connection)
        self.controller.upgrade([self.revision])
        with other_connection.begin():
            self.assertFalse(sa.inspect(other_connection).has_table("records"))
        other.upgrade(self.history)
        self.assertEqual(
            MigrationContext.configure(self.connection).get_current_heads(), ("001",)
        )

    def test_upgrade_preserves_rows_and_is_idempotent(self) -> None:
        self.controller.upgrade([self.revision])
        with self.connection.begin():
            self.connection.exec_driver_sql("INSERT INTO records VALUES (42)")
        self.assertEqual(self.controller.upgrade(self.history), "002")
        self.assertEqual(self.controller.upgrade(self.history), "002")
        row = self.connection.exec_driver_sql("SELECT id, note FROM records").one()
        self.assertEqual(tuple(row), (42, None))

    def test_unknown_revision_cannot_be_downgraded(self) -> None:
        self.controller.upgrade(self.history)
        with self.assertRaisesRegex(errors.MigrationHistoryError, "002.*001"):
            self.controller.upgrade([self.revision])
        self.assertEqual(
            MigrationContext.configure(self.connection).get_current_heads(), ("002",)
        )

    def test_rejects_multiple_database_heads(self) -> None:
        self.controller.upgrade([self.revision])
        with self.connection.begin():
            self.connection.exec_driver_sql(
                "INSERT INTO alembic_version VALUES ('other')"
            )
        with self.assertRaisesRegex(errors.MigrationHistoryError, "other"):
            self.controller.upgrade(self.history)

    def test_rejects_multiple_packaged_heads(self) -> None:
        with self.controller.config([]) as config:
            scripts = ScriptDirectory.from_config(config)
            branch = scripts.generate_revision("003", "other branch")
            with self.assertRaisesRegex(
                errors.MigrationHistoryError, "Expected one migration head"
            ):
                self.controller.upgrade([self.revision, Path(branch.path)])
        self.assertEqual(sa.inspect(self.connection).get_table_names(), [])

    def test_upgrade_requires_a_packaged_head(self) -> None:
        with self.assertRaisesRegex(
            errors.MigrationHistoryError, "Expected one migration head"
        ):
            self.controller.upgrade([])

    def test_rejects_unversioned_tables(self) -> None:
        with self.connection.begin():
            self.connection.exec_driver_sql("CREATE TABLE existing (id integer)")
        with self.assertRaisesRegex(errors.MigrationHistoryError, "existing"):
            self.controller.upgrade(self.history)

    def test_version_write_failure_rolls_back_schema_changes(self) -> None:
        self.controller.upgrade([self.revision])
        with self.connection.begin():
            self.connection.exec_driver_sql(
                "ALTER TABLE alembic_version ADD CHECK (version_num = '001')"
            )
        with self.assertRaises(sa.exc.IntegrityError):
            self.controller.upgrade(self.history)
        self.assertEqual(
            MigrationContext.configure(self.connection).get_current_heads(), ("001",)
        )
        self.assertEqual(
            [c["name"] for c in sa.inspect(self.connection).get_columns("records")],
            ["id"],
        )

    def _upgrade(self, ready: Barrier) -> str:
        with self.connection.engine.connect() as connection:
            ready.wait()
            return MigrationController(connection).upgrade(self.history)

    def test_competing_upgrades_reach_the_same_head(self) -> None:
        ready = Barrier(2, timeout=10)
        with ThreadPoolExecutor(max_workers=2) as pool:
            first = pool.submit(self._upgrade, ready)
            second = pool.submit(self._upgrade, ready)
            self.assertEqual(first.result(), "002")
            self.assertEqual(second.result(), "002")

    def test_rejects_duplicate_revision_names(self) -> None:
        with self.assertRaisesRegex(
            errors.InvalidRevisionFile, "Duplicate revision filename"
        ):
            self.enterContext(self.controller.config([self.revision] * 2))

    def test_rejects_non_revision_inputs(self) -> None:
        with self.assertRaisesRegex(
            errors.InvalidRevisionFile, "Expected a Python revision file"
        ):
            self.enterContext(self.controller.config([Path("__init__.py")]))


class DatabaseURLTest(unittest.TestCase):
    def test_requires_explicit_url(self) -> None:
        with self.assertRaisesRegex(
            errors.InvalidDatabaseURL, "DATABASE_URL is required"
        ):
            MigrationController._database_url("")

    def test_invalid_port_does_not_disclose_credentials(self) -> None:
        with self.assertRaisesRegex(
            errors.InvalidDatabaseURL, "^Invalid DATABASE_URL$"
        ):
            MigrationController._database_url(
                "postgresql://user:secret@localhost:invalid/db"
            )

    def test_rejects_other_dialects(self) -> None:
        with self.assertRaisesRegex(errors.InvalidDatabaseURL, "Postgres"):
            MigrationController._database_url("sqlite:///tmp.db")

    def test_selects_driver_and_preserves_connection_options(self) -> None:
        url = MigrationController._database_url(
            "postgresql://user:a%40b@localhost:5432/db?sslmode=require"
        )
        self.assertEqual(url.drivername, "postgresql+psycopg2")
        self.assertEqual(url.password, "a@b")
        self.assertEqual(url.query["sslmode"], "require")

    def test_driver_errors_hide_connection_details(self) -> None:
        url = "postgresql://user:secret@localhost/db?invalid_option=secret"
        with self.assertRaises(errors.MigrationExecutionError) as raised:
            with MigrationController.connect(url):
                self.fail("An unknown driver option must fail")
        self.assertNotIn("secret", str(raised.exception))
