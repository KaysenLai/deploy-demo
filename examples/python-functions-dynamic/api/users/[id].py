# api/users/[id].py → /api/users/:id（ASGI 入口，路由参数从 query 读取）
import json
from urllib.parse import parse_qs


async def app(scope, receive, send):
    if scope["type"] != "http":
        return
    query = parse_qs(scope["query_string"].decode())
    body = json.dumps(
        {"route": "/api/users/[id]", "path": scope["path"], "id": query["id"][0]}
    ).encode()
    await send(
        {
            "type": "http.response.start",
            "status": 200,
            "headers": [(b"content-type", b"application/json")],
        }
    )
    await send({"type": "http.response.body", "body": body})
