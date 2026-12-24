import asyncio
import json
import logging
import os

from fastapi import FastAPI, Request
from fastapi.responses import StreamingResponse

from routers import items

app = FastAPI(title="python-fastapi")
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)
app.include_router(items.router)


@app.get("/")
async def index(log_probe: str | None = None):
    if log_probe is not None:
        print(f"[log-probe] INFO fastapi probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING fastapi probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE fastapi line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE fastapi line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR fastapi probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC fastapi probe=%s", log_probe)
    return {"example": "python-fastapi", "mode": "framework", "protocol": "asgi"}


@app.post("/echo")
async def echo(payload: dict, request: Request):
    return {
        "method": request.method,
        "path": request.url.path,
        "query": dict(request.query_params),
        "body": payload,
    }


@app.get("/stream")
async def stream():
    async def events():
        for seq in range(3):
            yield f"data: {json.dumps({'seq': seq})}\n\n"
            await asyncio.sleep(0.2)

    return StreamingResponse(events(), media_type="text/event-stream")


if __name__ == "__main__":
    # 仅用于本地调试。平台以 main:app 方式导入，不会执行这里，端口由平台的 uvicorn 监听。
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", "3000")))
