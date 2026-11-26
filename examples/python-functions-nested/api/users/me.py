# api/users/me.py → /api/users/me（原生 WSGI 入口，不依赖框架）
from api._db import current_user
from api._lib.response import json_bytes, json_headers


def application(environ, start_response):
    body = json_bytes(current_user())
    start_response("200 OK", json_headers(body))
    return [body]
