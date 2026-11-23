import json
import os
from pathlib import Path
from uuid import uuid4

DEMO = "python-functions"
SAFE_HEADERS = (
    "host", "content-type", "content-length", "user-agent",
    "x-request-id", "x-demo-header", "x-test-header",
)


def read_build_id() -> str:
    build_id_file = Path(__file__).resolve().parents[1] / "build_id.txt"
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


def identity(entry: str) -> dict:
    return {
        "demo": DEMO, "entry": entry,
        "build_id": BUILD_ID, "instance_id": INSTANCE_ID,
    }


def request_info(
    method: str, path: str, query: str, raw_uri: str, headers,
) -> dict:
    return {
        "method": method, "path": path, "query": query, "raw_uri": raw_uri,
        "headers": {
            name.lower(): value for name, value in headers.items()
            if name.lower() in SAFE_HEADERS
        },
    }


def payload(entry: str, received, request: dict) -> dict:
    return {**identity(entry), "received": received, "request": request}


def reject_constant(value: str):
    raise ValueError(f"Invalid JSON constant: {value}")


def parse_json(body: bytes):
    return json.loads(body, parse_constant=reject_constant)


def sse_event(entry: str, index: int) -> str:
    data = json.dumps({**identity(entry), "index": index}, separators=(",", ":"))
    return f"event: message\ndata: {data}\n\n"
