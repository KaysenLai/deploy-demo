import asyncio
import json
import os
from pathlib import Path
from uuid import uuid4

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse, StreamingResponse

DEMO = "python-fastapi"
GREETING = "Hello from the ESA Python/Go MVP (FastAPI)."
SAFE_HEADERS = (
    "host", "content-type", "content-length", "user-agent",
    "x-request-id", "x-demo-header", "x-test-header",
)

app = FastAPI()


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


def no_store(payload: dict, status_code: int = 200) -> JSONResponse:
    return JSONResponse(
        payload, status_code=status_code, headers={"Cache-Control": "no-store"}
    )


def request_info(request: Request) -> dict:
    query = request.scope.get("query_string", b"").decode("latin-1")
    raw_path = request.scope.get(
        "raw_path", request.scope["path"].encode("utf-8")
    ).decode("latin-1")
    return {
        "method": request.method,
        "path": request.scope["path"],
        "query": query,
        "raw_uri": raw_path + ("?" + query if query else ""),
        "headers": {
            name: request.headers[name]
            for name in SAFE_HEADERS if name in request.headers
        },
    }


def reject_constant(value: str):
    raise ValueError(f"Invalid JSON constant: {value}")


@app.get("/healthz")
def healthz() -> JSONResponse:
    return no_store({"status": "ok"})


@app.get("/hello")
def hello() -> JSONResponse:
    return no_store({**identity(), "greeting": GREETING})


@app.post("/echo")
async def echo(request: Request) -> JSONResponse:
    try:
        received = json.loads(await request.body(), parse_constant=reject_constant)
    except (ValueError, UnicodeError):
        return no_store({"error": "Invalid JSON"}, 400)
    return no_store({
        **identity(), "received": received, "request": request_info(request),
    })


async def stream_events():
    for index in range(1, 4):
        data = json.dumps({**identity(), "index": index}, separators=(",", ":"))
        yield f"event: message\ndata: {data}\n\n"
        if index < 3:
            await asyncio.sleep(0.2)


@app.get("/stream")
async def stream() -> StreamingResponse:
    return StreamingResponse(
        stream_events(), media_type="text/event-stream",
        headers={"Cache-Control": "no-store", "X-Accel-Buffering": "no"},
    )
