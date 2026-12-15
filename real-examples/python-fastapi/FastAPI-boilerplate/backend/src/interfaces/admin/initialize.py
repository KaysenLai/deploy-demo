"""SQLAdmin interface initialization.

The admin panel depends on a database engine, which is disabled in this local mock
runtime, so the interface is intentionally not mounted.
"""

from fastapi import FastAPI

from ...infrastructure.logging import get_logger

logger = get_logger()


def create_admin_interface(app: FastAPI) -> None:
    """Skip mounting SQLAdmin because database access is disabled."""
    logger.info("SQLAdmin interface is disabled in the local mock runtime (no database connection)")
    return None


def install(app: FastAPI) -> None:
    """Do not mount the database-backed admin panel."""
    create_admin_interface(app)
