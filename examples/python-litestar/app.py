import asyncio
import json
import os

from litestar import Litestar, Request, Response, get, post
from litestar.response import Stream


@get("/")
async def index() -> dict:
    return {"example": "python-litestar", "mode": "framework", "protocol": "asgi"}


@get("/items/{item_id:int}")
async def get_item(item_id: int) -> dict:
    return {"id": item_id}


@post("/echo", status_code=200)
async def echo(request: Request) -> dict | Response:
    try:
        payload = json.loads(await request.body())
    except json.JSONDecodeError:
        return Response({"error": "request body must be JSON"}, status_code=400)
    return {
        "method": request.method,
        "path": request.url.path,
        "query": dict(request.query_params),
        "body": payload,
    }


@get("/stream")
async def stream() -> Stream:
    async def events():
        for seq in range(3):
            yield f"data: {json.dumps({'seq': seq})}\n\n"
            await asyncio.sleep(0.2)

    return Stream(events(), media_type="text/event-stream")


app = Litestar(
    route_handlers=[index, get_item, echo, stream],
)


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", "3000")))