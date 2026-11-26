import asyncio
import json
import os

from starlette.applications import Starlette
from starlette.responses import JSONResponse, StreamingResponse
from starlette.routing import Route


async def index(request):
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
