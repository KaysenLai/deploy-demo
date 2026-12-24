# api/users/me.py → /api/users/me（静态段优先于 [id]）
import json
import logging
from http.server import BaseHTTPRequestHandler
from urllib.parse import parse_qs, urlparse

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


class handler(BaseHTTPRequestHandler):
    def do_GET(self):
        log_probe = parse_qs(urlparse(self.path).query).get("log_probe", [None])[0]
        if log_probe is not None:
            print(f"[log-probe] INFO functions-dynamic probe={log_probe}", flush=True)
            probe_logger.warning(
                "[log-probe] WARNING functions-dynamic probe=%s", log_probe
            )
            print(
                f"[log-probe] MULTILINE functions-dynamic line1 probe={log_probe}\n"
                f"[log-probe] MULTILINE functions-dynamic line2 probe={log_probe}",
                flush=True,
            )
            if log_probe == "error":
                try:
                    raise RuntimeError(
                        f"[log-probe] ERROR functions-dynamic probe={log_probe}"
                    )
                except RuntimeError:
                    probe_logger.exception(
                        "[log-probe] EXC functions-dynamic probe=%s", log_probe
                    )
        body = json.dumps({"route": "/api/users/me", "user": "me"}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
