"""Public mock endpoints implemented with native Django views."""

import asyncio

from django.http import JsonResponse

MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


def mock_sync(request):
    """Synchronous function-based view returning JSON."""
    return JsonResponse(
        {
            "mock": "ok",
            "mode": "sync",
            "framework": "django",
            "items": MOCK_ITEMS,
        }
    )


async def mock_async(request):
    """Native Django async view (async def) returning JSON."""
    await asyncio.sleep(0)
    return JsonResponse(
        {
            "mock": "ok",
            "mode": "async",
            "framework": "django",
            "task": {"id": 1, "status": "done"},
        }
    )


def mock_item(request, pk):
    """Synchronous view with a path parameter; unknown ids return 404."""
    for item in MOCK_ITEMS:
        if item["id"] == pk:
            return JsonResponse(
                {
                    "mock": "ok",
                    "mode": "sync",
                    "framework": "django",
                    "item": item,
                }
            )
    return JsonResponse(
        {"mock": "ok", "mode": "sync", "framework": "django", "error": "not found"},
        status=404,
    )
