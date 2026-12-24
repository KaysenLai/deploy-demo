"""Public mock endpoints implemented with native Django views."""

import asyncio
import logging

from django.http import JsonResponse

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)

MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


def mock_sync(request):
    """Synchronous function-based view returning JSON."""
    log_probe = request.GET.get("log_probe")
    if log_probe is not None:
        print(f"[log-probe] INFO django probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING django probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE django line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE django line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR django probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC django probe=%s", log_probe)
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
