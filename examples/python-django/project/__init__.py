import json
import os
from pathlib import Path
from uuid import uuid4

DEMO = "python-django"
GREETING = "Hello from the ESA Python/Go MVP (Django)."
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


def identity() -> dict:
    return {"demo": DEMO, "build_id": BUILD_ID, "instance_id": INSTANCE_ID}
