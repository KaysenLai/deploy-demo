import asyncio

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse, StreamingResponse

from api._shared import parse_json, payload, request_info, sse_event

ENTRY = "api/index.py"
app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None)


def no_store(data: dict, status_code: int = 200) -> JSONResponse:
    return JSONResponse(
        data, status_code=status_code, headers={"Cache-Control": "no-store"}
    )


async def stream_events():
    for index in range(1, 4):
        yield sse_event(ENTRY, index)
        if index < 3:
            await asyncio.sleep(0.2)


@app.api_route("/api", methods=["GET", "POST"])
async def index(request: Request):
    query = request.scope.get("query_string", b"").decode("latin-1")
    raw_path = request.scope.get(
        "raw_path", request.scope["path"].encode("utf-8")
    ).decode("latin-1")
    if request.method == "GET" and "stream=1" in query.split("&"):
        return StreamingResponse(
            stream_events(), media_type="text/event-stream",
            headers={"Cache-Control": "no-store", "X-Accel-Buffering": "no"},
        )
    received = None
    if request.method == "POST":
        try:
            received = parse_json(await request.body())
        except (ValueError, UnicodeError):
            return no_store({"error": "Invalid JSON"}, 400)
    info = request_info(
        request.method, request.scope["path"], query,
        raw_path + ("?" + query if query else ""), request.headers,
    )
    return no_store(payload(ENTRY, received, info))
