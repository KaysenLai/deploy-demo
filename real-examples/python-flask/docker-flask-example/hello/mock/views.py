from flask import Blueprint, jsonify

mock = Blueprint("mock", __name__)

MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


@mock.get("/mock/sync")
def sync_view():
    """Synchronous mock view."""
    return jsonify(
        {
            "mock": "ok",
            "mode": "sync",
            "framework": "flask",
            "items": MOCK_ITEMS,
        }
    )


@mock.get("/mock/async")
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


@mock.get("/mock/items/<int:item_id>")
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
