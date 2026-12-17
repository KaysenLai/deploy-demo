"""Database access is intentionally disabled in this local mock runtime.

No engine is created at import time and no database connection is opened. Runtime
data endpoints that require a database degrade with an explicit 503 response.
"""

from sqlmodel import Session


class DatabaseDisabledError(RuntimeError):
    """Raised when code attempts to use the disabled database layer."""


def init_db(session: Session) -> None:
    """No-op kept for backwards compatibility; database seeding is removed."""
    return None


def get_engine() -> None:
    """Database engine creation is disabled in mock mode."""
    raise DatabaseDisabledError("Database access is disabled in the local mock runtime")
