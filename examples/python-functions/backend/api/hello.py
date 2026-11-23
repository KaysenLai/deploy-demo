import json
from http.server import BaseHTTPRequestHandler
from urllib.parse import unquote

from api._shared import parse_json, payload, request_info

ENTRY = "api/hello.py"


class handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.respond()

    def do_POST(self):
        self.respond()

    def respond(self):
        raw_path, _, query = self.path.partition("?")
        path = unquote(raw_path)
        if path != "/api/hello":
            self.send_json({"error": "Not found"}, 404)
            return
        received = None
        if self.command == "POST":
            try:
                length = int(self.headers.get("Content-Length", "0"))
                if length < 0:
                    raise ValueError("Invalid Content-Length")
                if length > 1024 * 1024:
                    self.send_json({"error": "Request body too large"}, 413)
                    return
                received = parse_json(self.rfile.read(length))
            except (ValueError, UnicodeError):
                self.send_json({"error": "Invalid JSON"}, 400)
                return
        info = request_info(
            self.command, path, query, self.path, self.headers,
        )
        self.send_json(payload(ENTRY, received, info))

    def send_json(self, data: dict, status: int = 200):
        body = json.dumps(
            data, separators=(",", ":"), ensure_ascii=True, allow_nan=False,
        ).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, format, *args):
        pass
