# api/orders/list.py → /api/orders/list
from http.server import BaseHTTPRequestHandler
from urllib.parse import parse_qs, urlparse

from api._db import ORDERS
from api._lib.response import json_bytes, json_headers


class handler(BaseHTTPRequestHandler):
    def do_GET(self):
        user_id = parse_qs(urlparse(self.path).query).get("user_id", [None])[0]
        orders = [o for o in ORDERS if user_id is None or o["user_id"] == user_id]
        body = json_bytes(orders)
        self.send_response(200)
        for name, value in json_headers(body):
            self.send_header(name, value)
        self.end_headers()
        self.wfile.write(body)
