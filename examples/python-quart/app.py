import asyncio
import json
import logging
import os

from quart import Quart, Response, jsonify, request

app = Quart(__name__)
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


@app.get("/")
async def index():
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
    return jsonify({"example": "python-quart", "mode": "framework", "protocol": "asgi"})


@app.get("/items/<int:item_id>")
async def get_item(item_id):
    return jsonify({"id": item_id})


@app.post("/echo")
async def echo():
    payload = await request.get_json(silent=True)
    if payload is None:
        return jsonify({"error": "request body must be JSON"}), 400
    return jsonify(
        {
            "method": request.method,
            "path": request.path,
            "query": request.args.to_dict(),
            "body": payload,
        }
    )


@app.get("/stream")
async def stream():
    async def events():
        for seq in range(3):
            yield f"data: {json.dumps({'seq': seq})}\n\n"
            await asyncio.sleep(0.2)

    return Response(events(), mimetype="text/event-stream")


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", "3000")))