import logging

from flask import Blueprint, jsonify, request

mock_blueprint = Blueprint("mock", __name__)
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)

MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


@mock_blueprint.get("/mock/sync")
def sync_view():
    """Synchronous mock view (public, no login/CSRF required)."""
    log_probe = request.args.get("log_probe")
    if log_probe is not None:
        print(f"[log-probe] INFO flask probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING flask probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE flask line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE flask line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR flask probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC flask probe=%s", log_probe)
    return jsonify(
        {
            "mock": "ok",
            "mode": "sync",
            "framework": "flask",
            "items": MOCK_ITEMS,
        }
    )


@mock_blueprint.get("/mock/async")
async def async_view():
    """Flask 3 native async mock view (requires asgiref)."""
    return jsonify(
        {
            "mock": "ok",
            "mode": "async",
            "framework": "flask",
            "task": {"id": 1, "status": "done"},
        }
    )


@mock_blueprint.get("/mock/items/<int:item_id>")
def item_view(item_id):
    """Synchronous mock view with a path parameter."""
    item = next((item for item in MOCK_ITEMS if item["id"] == item_id), None)
    if item is None:
        return jsonify({"mock": "ok", "error": "not found"}), 404
    return jsonify(
        {
            "mock": "ok",
            "mode": "sync",
            "framework": "flask",
            "item": item,
        }
    )
