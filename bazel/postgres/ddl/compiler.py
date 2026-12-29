"""Compile SQLAlchemy metadata to a standalone PostgreSQL script offline."""

from itertools import groupby

import sqlalchemy as sa
from sqlalchemy.engine import Dialect
from sqlalchemy.engine.mock import MockConnection
from sqlalchemy.schema import AddConstraint, CreateIndex, SetConstraintComment


class DDLCollector:
    """Receive the ordered DDL events emitted by SQLAlchemy's create_all."""

    def __init__(self) -> None:
        self.statements: list[sa.ExecutableDDLElement] = []

    def emit(self, statement: sa.ExecutableDDLElement, parameters: object) -> None:
        self.statements.append(statement)


def render(metadata: sa.MetaData, dialect: Dialect) -> str:
    collector = DDLCollector()
    # SQLAlchemy's offline DDL connection dispatches events without a DBAPI.
    metadata.create_all(MockConnection(dialect, collector.emit), checkfirst=False)
    script = []
    for kind, group in groupby(collector.statements, key=type):
        lines = [str(ddl.compile(dialect=dialect)).strip() for ddl in group]
        # SQLAlchemy visits these collections as sets. Preserve dependency order
        # between groups, particularly enum creation before tables.
        if kind in (CreateIndex, AddConstraint, SetConstraintComment):
            lines.sort()
        script.extend(f"{line};\n" for line in lines)
    return "\n".join(script)
