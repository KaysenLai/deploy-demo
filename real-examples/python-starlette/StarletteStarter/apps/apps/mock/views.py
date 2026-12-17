"""Public mock endpoints implemented with native Starlette request handlers."""

import asyncio

from starlette.requests import Request
from starlette.responses import JSONResponse

MOCK_FRAMEWORK = "starlette"
MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


def mock_sync(request: Request) -> JSONResponse:
    """Synchronous endpoint: Starlette runs plain ``def`` handlers in a threadpool."""
    return JSONResponse(
        {
            "mock": "ok",
            "mode": "sync",
            "framework": MOCK_FRAMEWORK,
            "items": MOCK_ITEMS,
        }
    )


async def mock_async(request: Request) -> JSONResponse:
    """Native asynchronous endpoint using ``async def`` and ``await``."""
    await asyncio.sleep(0)
    return JSONResponse(
        {
            "mock": "ok",
            "mode": "async",
            "framework": MOCK_FRAMEWORK,
            "task": {"id": 1, "status": "done"},
        }
    )


def mock_item(request: Request) -> JSONResponse:
    """Synchronous path-parameter endpoint ``/mock/items/{item_id:int}``."""
    item_id = request.path_params["item_id"]
    for item in MOCK_ITEMS:
        if item["id"] == item_id:
            return JSONResponse(
                {
                    "mock": "ok",
                    "mode": "sync",
                    "framework": MOCK_FRAMEWORK,
                    "item": item,
                }
            )
    return JSONResponse({"detail": "Not Found"}, status_code=404)
