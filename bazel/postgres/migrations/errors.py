"""Failures reported by migration and schema commands."""


class InvalidDatabaseURL(ValueError):
    """The supplied URL cannot identify a Postgres database."""


class InvalidRevisionFile(ValueError):
    """A revision source cannot be packaged into the declared history."""


class MigrationHistoryError(ValueError):
    """The database and packaged revisions have no unambiguous upgrade path."""


class InvalidOutputDirectory(ValueError):
    """The target package cannot be resolved safely inside the workspace."""


class MigrationExecutionError(RuntimeError):
    """The migration failed to execute or produced an unexpected result."""
