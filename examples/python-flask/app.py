import json
import os
import time
from pathlib import Path
from urllib.parse import quote
from uuid import uuid4

from flask import Flask, Response, jsonify, request

DEMO = "python-flask"
GREETING = "Hello from the ESA Python/Go MVP (Flask)."
SAFE_HEADERS = (
    "host", "content-type", "content-length", "user-agent",
    "x-request-id", "x-demo-header", "x-test-header",
)

app = Flask(__name__)


def read_build_id() -> str:
    build_id_file = Path(__file__).with_name("build_id.txt")
    if build_id_file.is_file():
        value = build_id_file.read_text(encoding="utf-8").strip()
        if value:
            return value
    return os.environ.get("BUILD_ID", "local-dev")


BUILD_ID = read_build_id()
INSTANCE_ID = str(uuid4())
print(json.dumps({
    "event": "init", "demo": DEMO,
    "build_id": BUILD_ID, "instance_id": INSTANCE_ID,
}), flush=True)


def identity() -> dict:
    return {"demo": DEMO, "build_id": BUILD_ID, "instance_id": INSTANCE_ID}


def request_info() -> dict:
    query = request.query_string.decode("latin-1")
    raw_uri = (
        request.environ.get("RAW_URI") or request.environ.get("REQUEST_URI")
        or quote(request.path, safe="/") + ("?" + query if query else "")
    )
    return {
        "method": request.method,
        "path": request.path,
        "query": query,
        "raw_uri": raw_uri,
        "headers": {
            name: request.headers[name]
            for name in SAFE_HEADERS if name in request.headers
        },
    }


def reject_constant(value: str):
    raise ValueError(f"Invalid JSON constant: {value}")


@app.after_request
def disable_cache(response):
    response.headers["Cache-Control"] = "no-store"
    return response


@app.get("/healthz")
def healthz():
    return jsonify(status="ok")


@app.get("/hello")
def hello():
    return jsonify(**identity(), greeting=GREETING)


@app.post("/echo")
def echo():
    try:
        received = json.loads(request.get_data(), parse_constant=reject_constant)
    except (ValueError, UnicodeError):
        return jsonify(error="Invalid JSON"), 400
    return jsonify(**identity(), received=received, request=request_info())


def stream_events():
    for index in range(1, 4):
        data = json.dumps({**identity(), "index": index}, separators=(",", ":"))
        yield f"event: message\ndata: {data}\n\n"
        if index < 3:
            time.sleep(0.2)


@app.get("/stream")
def stream():
    return Response(
        stream_events(), mimetype="text/event-stream",
        headers={"X-Accel-Buffering": "no"},
    )
