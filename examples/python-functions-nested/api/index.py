# api/index.py → /api（BaseHTTPRequestHandler 入口）
from http.server import BaseHTTPRequestHandler

# 共享模块使用以 api 开头的绝对导入
from api._lib.response import json_bytes, json_headers


class handler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = json_bytes(
            {
                "example": "python-functions-nested",
                "routes": ["/api", "/api/users", "/api/users/me", "/api/orders/list"],
            }
        )
        self.send_response(200)
        for name, value in json_headers(body):
            self.send_header(name, value)
        self.end_headers()
        self.wfile.write(body)
