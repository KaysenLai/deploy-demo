import json
import logging
import os
import time

import bottle
from bottle import HTTPResponse, request, response

app = bottle.Bottle()
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


@app.get("/")
def index():
    log_probe = request.query.get("log_probe")
    if log_probe is not None:
        print(f"[log-probe] INFO bottle probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING bottle probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE bottle line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE bottle line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR bottle probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC bottle probe=%s", log_probe)
    return {"example": "python-bottle", "mode": "framework", "protocol": "wsgi"}


@app.get("/items/<item_id:int>")
def get_item(item_id):
    return {"id": item_id}


@app.post("/echo")
def echo():
    try:
        payload = request.json
    except bottle.HTTPError:
        payload = None
    if payload is None:
        return HTTPResponse({"error": "request body must be JSON"}, status=400)
    return {
        "method": request.method,
        "path": request.path,
        "query": dict(request.query),
        "body": payload,
    }


@app.get("/stream")
def stream():
    response.content_type = "text/event-stream"
    for seq in range(3):
        yield f"data: {json.dumps({'seq': seq})}\n\n"
        time.sleep(0.2)


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=int(os.getenv("PORT", "3000")))
