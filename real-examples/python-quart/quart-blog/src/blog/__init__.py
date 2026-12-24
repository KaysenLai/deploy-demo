import asyncio
import logging

from quart import jsonify
from quart import Quart
from quart import redirect
from quart import render_template
from quart import request
from quart import url_for

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)

app = Quart(__name__)

# In-memory article store (no SQLite / database connection).
_posts: list[dict[str, str]] = []

MOCK_FRAMEWORK = "quart"
MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


def reset_posts() -> None:
    """Clear the in-memory article list (used by tests)."""
    _posts.clear()


@app.get("/")
async def posts():
    return await render_template("posts.html", posts=list(_posts))


@app.route("/create/", methods=["GET", "POST"])
async def create():
    if request.method == "POST":
        form = await request.form
        _posts.insert(0, {"title": form["title"], "text": form["text"]})
        return redirect(url_for("posts"))
    else:
        return await render_template("create.html")


@app.get("/mock/sync")
def mock_sync():
    """Synchronous view: Quart auto-wraps plain def views with run_sync/executor."""
    log_probe = request.args.get("log_probe")
    if log_probe is not None:
        print(f"[log-probe] INFO quart probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING quart probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE quart line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE quart line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR quart probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC quart probe=%s", log_probe)
    return jsonify(
        {
            "mock": "ok",
            "mode": "sync",
            "framework": MOCK_FRAMEWORK,
            "items": MOCK_ITEMS,
        }
    )


@app.get("/mock/async")
async def mock_async():
    await asyncio.sleep(0)
    return jsonify(
        {
            "mock": "ok",
            "mode": "async",
            "framework": MOCK_FRAMEWORK,
            "task": {"id": 1, "status": "done"},
        }
    )


@app.get("/mock/items/<int:item_id>")
def mock_item(item_id: int):
    for item in MOCK_ITEMS:
        if item["id"] == item_id:
            return jsonify(
                {
                    "mock": "ok",
                    "mode": "sync",
                    "framework": MOCK_FRAMEWORK,
                    "item": item,
                }
            )
    return jsonify({"detail": "Not Found"}), 404


def run() -> None:
    app.run()
