# api/orders/list.py → /api/orders/list
import logging
from http.server import BaseHTTPRequestHandler
from urllib.parse import parse_qs, urlparse

from api._db import ORDERS
from api._lib.response import json_bytes, json_headers

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


class handler(BaseHTTPRequestHandler):
    def do_GET(self):
        log_probe = parse_qs(urlparse(self.path).query).get("log_probe", [None])[0]
        if log_probe is not None:
            print(f"[log-probe] INFO functions-nested-handler probe={log_probe}", flush=True)
            probe_logger.warning(
                "[log-probe] WARNING functions-nested-handler probe=%s", log_probe
            )
            print(
                f"[log-probe] MULTILINE functions-nested-handler line1 probe={log_probe}\n"
                f"[log-probe] MULTILINE functions-nested-handler line2 probe={log_probe}",
                flush=True,
            )
            if log_probe == "error":
                try:
                    raise RuntimeError(
                        f"[log-probe] ERROR functions-nested-handler probe={log_probe}"
                    )
                except RuntimeError:
                    probe_logger.exception(
                        "[log-probe] EXC functions-nested-handler probe=%s", log_probe
                    )
        user_id = parse_qs(urlparse(self.path).query).get("user_id", [None])[0]
        orders = [o for o in ORDERS if user_id is None or o["user_id"] == user_id]
        body = json_bytes(orders)
        self.send_response(200)
        for name, value in json_headers(body):
            self.send_header(name, value)
        self.end_headers()
        self.wfile.write(body)
