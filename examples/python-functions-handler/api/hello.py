# api/hello.py → /api/hello
import json
import logging
from http.server import BaseHTTPRequestHandler
from urllib.parse import parse_qs, urlparse

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


class handler(BaseHTTPRequestHandler):
    def do_GET(self):
        query = parse_qs(urlparse(self.path).query)
        log_probe = query.get("log_probe", [None])[0]
        if log_probe is not None:
            print(f"[log-probe] INFO functions-handler probe={log_probe}", flush=True)
            probe_logger.warning(
                "[log-probe] WARNING functions-handler probe=%s", log_probe
            )
            print(
                f"[log-probe] MULTILINE functions-handler line1 probe={log_probe}\n"
                f"[log-probe] MULTILINE functions-handler line2 probe={log_probe}",
                flush=True,
            )
            if log_probe == "error":
                try:
                    raise RuntimeError(
                        f"[log-probe] ERROR functions-handler probe={log_probe}"
                    )
                except RuntimeError:
                    probe_logger.exception(
                        "[log-probe] EXC functions-handler probe=%s", log_probe
                    )
        name = query.get("name", ["world"])[0]
        self._send_json(200, {"message": f"hello, {name}"})

    def do_POST(self):
        length = int(self.headers.get("Content-Length") or 0)
        try:
            payload = json.loads(self.rfile.read(length) or b"null")
        except json.JSONDecodeError:
            self._send_json(400, {"error": "request body must be JSON"})
            return
        self._send_json(200, {"method": "POST", "body": payload})

    # 未定义 do_PUT 等方法时，标准库默认返回 501

    def _send_json(self, status, data):
        body = json.dumps(data).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
