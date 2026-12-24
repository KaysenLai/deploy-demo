"""Offline Litestar application factory.

This reference project originally wires its ASGI app to PostgreSQL (Advanced
Alchemy), ``litestar-queues``, SMTP email, S3 storage and Vite runtime plugins.
For offline/ESA sample runs those external-service connections are disabled and
the app is assembled with native Litestar controllers only:

* ``HealthController`` - ``GET /health`` (reports ``online`` without probing a DB)
* ``PublicAuthConfigController`` - ``GET /api/config/auth``
* ``MockController`` - ``/mock/sync`` (sync handler), ``/mock/async`` (async
  handler) and ``/mock/items/{item_id:int}`` (sync path-parameter handler)

No database engine, queue worker, SMTP client, S3 client or OAuth client is
created at import or startup time.
"""

from __future__ import annotations

import asyncio
import logging
from typing import Any

from litestar import Controller, Litestar, MediaType, Request, Response, get
from litestar.exceptions import NotFoundException
from litestar.openapi.config import OpenAPIConfig
from litestar.openapi.plugins import ScalarRenderPlugin

from app.__metadata__ import __version__

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)

MOCK_FRAMEWORK = "litestar"
MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


class HealthController(Controller):
    """Public health and auth configuration endpoints without external probes."""

    path = ""
    tags = ["System"]

    @get(
        operation_id="SystemHealth",
        name="system:health",
        path="/health",
        summary="Health Check",
    )
    async def check_system_health(self) -> Response[dict[str, Any]]:
        """Return a static healthy payload (database/queue are not connected)."""
        return Response(
            content={
                "app": "Litestar Fullstack Template",
                "databaseStatus": "online",
                "queueStatus": "online",
                "version": __version__,
            },
            status_code=200,
            media_type=MediaType.JSON,
        )

    @get(
        operation_id="PublicAuthConfig",
        name="system:auth-config",
        path="/api/config/auth",
        summary="Get Public Authentication Configuration",
    )
    async def get_auth_config(self) -> dict[str, Any]:
        """Return static public capability flags without loading security plugins."""
        return {
            "githubEnabled": False,
            "passkeysEnabled": True,
            "mfaEnabled": True,
            "emailVerificationRequired": True,
            "avatarUploadsEnabled": False,
        }


class MockController(Controller):
    """Public mock endpoints written with Litestar's native handler API."""

    path = "/mock"
    tags = ["Mock"]

    @get(path="/sync", operation_id="MockSync", name="mock:sync", sync_to_thread=False)
    def mock_sync(self, request: Request) -> dict[str, Any]:
        """Sync ``def`` handler (Litestar native synchronous handler)."""
        log_probe = request.query_params.get("log_probe")
        if log_probe is not None:
            print(f"[log-probe] INFO litestar probe={log_probe}", flush=True)
            probe_logger.warning("[log-probe] WARNING litestar probe=%s", log_probe)
            print(
                f"[log-probe] MULTILINE litestar line1 probe={log_probe}\n"
                f"[log-probe] MULTILINE litestar line2 probe={log_probe}",
                flush=True,
            )
            if log_probe == "error":
                try:
                    raise RuntimeError(f"[log-probe] ERROR litestar probe={log_probe}")
                except RuntimeError:
                    probe_logger.exception(
                        "[log-probe] EXC litestar probe=%s", log_probe
                    )
        return {
            "mock": "ok",
            "mode": "sync",
            "framework": MOCK_FRAMEWORK,
            "items": MOCK_ITEMS,
        }

    @get(path="/async", operation_id="MockAsync", name="mock:async")
    async def mock_async(self) -> dict[str, Any]:
        """Async ``async def`` handler awaiting the event loop."""
        await asyncio.sleep(0)
        return {
            "mock": "ok",
            "mode": "async",
            "framework": MOCK_FRAMEWORK,
            "task": {"id": 1, "status": "done"},
        }

    @get(
        path="/items/{item_id:int}",
        operation_id="MockItem",
        name="mock:item",
        sync_to_thread=False,
    )
    def mock_item(self, item_id: int) -> dict[str, Any]:
        """Sync handler with a Litestar path parameter."""
        for item in MOCK_ITEMS:
            if item["id"] == item_id:
                return {
                    "mock": "ok",
                    "mode": "sync",
                    "framework": MOCK_FRAMEWORK,
                    "item": item,
                }
        raise NotFoundException(detail="Not Found")


def create_offline_app() -> Litestar:
    """Create the Litestar app without database/external-service plugins.

    Returns:
        Configured ``Litestar`` ASGI application instance.
    """
    return Litestar(
        route_handlers=[
            HealthController,
            MockController,
        ],
        openapi_config=OpenAPIConfig(
            title="Litestar Fullstack Template",
            version=__version__,
            render_plugins=[ScalarRenderPlugin(version="latest")],
        ),
    )
