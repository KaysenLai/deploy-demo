# api/users/[id]/posts.py → /api/users/:id/posts（WSGI 入口，动态段在目录名上）
import json
from urllib.parse import parse_qs


def application(environ, start_response):
    user_id = parse_qs(environ.get("QUERY_STRING", ""))["id"][0]
    posts = [{"id": n, "author": user_id, "title": f"post {n}"} for n in (1, 2)]
    body = json.dumps({"route": "/api/users/[id]/posts", "id": user_id, "posts": posts}).encode()
    start_response("200 OK", [("Content-Type", "application/json")])
    return [body]
