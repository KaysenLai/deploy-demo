# api/users/index.py → /api/users（原生 ASGI 入口，不依赖框架）
from api._db import USERS
from api._lib.response import json_bytes, json_headers


async def app(scope, receive, send):
    if scope["type"] != "http":
        return
    body = json_bytes(list(USERS.values()))
    headers = [(k.encode(), v.encode()) for k, v in json_headers(body)]
    await send({"type": "http.response.start", "status": 200, "headers": headers})
    await send({"type": "http.response.body", "body": body})
