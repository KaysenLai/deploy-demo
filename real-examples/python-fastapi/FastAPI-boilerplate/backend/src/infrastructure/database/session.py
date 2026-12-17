"""Database layer disables all connections in the local mock runtime.

No engine or connection is created at import time or during application startup.
FastAPI dependencies that expect an ``AsyncSession`` receive a placeholder session
that raises ``DatabaseDisabledError`` only if code actually tries to execute a query.
"""

from collections.abc import AsyncGenerator
from typing import Any, cast

from sqlalchemy import MetaData
from sqlalchemy.ext.asyncio import AsyncEngine, AsyncSession
from sqlalchemy.orm import DeclarativeBase, MappedAsDataclass


class DatabaseDisabledError(RuntimeError):
    """Raised when application code attempts to use the disabled database layer."""


class DisabledAsyncSession:
    """Placeholder session returned by the dependency; any database use fails clearly."""

    async def __aenter__(self) -> "DisabledAsyncSession":
        return self

    async def __aexit__(self, *exc_info: object) -> bool:
        return False

    async def close(self) -> None:
        return None

    def _disabled(self, *args: Any, **kwargs: Any) -> Any:
        raise DatabaseDisabledError("Database access is disabled in the local mock runtime")

    async def _disabled_async(self, *args: Any, **kwargs: Any) -> Any:
        raise DatabaseDisabledError("Database access is disabled in the local mock runtime")

    execute = _disabled_async
    commit = _disabled_async
    rollback = _disabled_async
    refresh = _disabled_async
    flush = _disabled_async
    delete = _disabled_async
    merge = _disabled_async
    get = _disabled_async
    scalars = _disabled_async
    scalar = _disabled_async
    connection = _disabled_async
    begin = _disabled_async

    add = _disabled
    add_all = _disabled

    def __getattr__(self, name: str) -> Any:
        if name.startswith("__"):
            raise AttributeError(name)

        return self._disabled_async


def build_engine(url: str | None = None, **overrides: Any) -> AsyncEngine:
    """Engine creation is disabled in the local mock runtime."""
    raise DatabaseDisabledError("Database connections are disabled in the local mock runtime")


def get_engine() -> AsyncEngine:
    """Returning a shared engine is disabled in the local mock runtime."""
    raise DatabaseDisabledError("Database connections are disabled in the local mock runtime")


def get_session_factory() -> Any:
    """Session factories are disabled in the local mock runtime."""
    raise DatabaseDisabledError("Database connections are disabled in the local mock runtime")


def local_session() -> AsyncSession:
    """Return a placeholder session that raises only if it is actually used."""
    return cast(AsyncSession, DisabledAsyncSession())


async def dispose_engine() -> None:
    """There is never an engine to dispose in the local mock runtime."""
    return None


NAMING_CONVENTION = {
    "ix": "ix_%(column_0_label)s",
    "uq": "uq_%(table_name)s_%(column_0_name)s",
    "ck": "ck_%(table_name)s_%(constraint_name)s",
    "fk": "fk_%(table_name)s_%(column_0_name)s_%(referred_table_name)s",
    "pk": "pk_%(table_name)s",
}


class Base(DeclarativeBase, MappedAsDataclass):
    """Base class for all database models (metadata only; no engine/connection)."""

    metadata = MetaData(naming_convention=NAMING_CONVENTION)


async def async_session() -> AsyncGenerator[AsyncSession, None]:
    """FastAPI dependency yielding a placeholder session without any database connection."""
    yield cast(AsyncSession, DisabledAsyncSession())


async def create_tables() -> None:
    """Table creation is disabled in the local mock runtime."""
    raise DatabaseDisabledError("Database table creation is disabled in the local mock runtime")


def __getattr__(name: str) -> AsyncEngine:
    """Keep the deprecated module-level ``engine`` importable; it fails clearly if used."""
    if name == "engine":
        return get_engine()

    raise AttributeError(f"module {__name__!r} has no attribute {name!r}")
