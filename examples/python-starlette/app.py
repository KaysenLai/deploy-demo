import asyncio
import json
import logging
import os

from starlette.applications import Starlette
from starlette.responses import JSONResponse, StreamingResponse
from starlette.routing import Route

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


async def index(request):
    log_probe = request.query_params.get("log_probe")
    if log_probe is not None:
        print(f"[log-probe] INFO starlette probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING starlette probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE starlette line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE starlette line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR starlette probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC starlette probe=%s", log_probe)
    return JSONResponse({"example": "python-starlette", "mode": "framework", "protocol": "asgi"})


async def get_item(request):
    return JSONResponse({"id": request.path_params["item_id"]})


async def echo(request):
    try:
        payload = await request.json()
    except json.JSONDecodeError:
        return JSONResponse({"error": "request body must be JSON"}, status_code=400)
    return JSONResponse(
        {
            "method": request.method,
            "path": request.url.path,
            "query": dict(request.query_params),
            "body": payload,
        }
    )


async def stream(request):
    async def events():
        for seq in range(3):
            yield f"data: {json.dumps({'seq': seq})}\n\n"
            await asyncio.sleep(0.2)

    return StreamingResponse(events(), media_type="text/event-stream")


app = Starlette(
    routes=[
        Route("/", index),
        Route("/items/{item_id:int}", get_item),
        Route("/echo", echo, methods=["POST"]),
        Route("/stream", stream),
    ]
)


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", "3000")))
