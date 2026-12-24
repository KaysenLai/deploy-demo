# api/users/index.py → /api/users（原生 ASGI 入口，不依赖框架）
import logging
from urllib.parse import parse_qs

from api._db import USERS
from api._lib.response import json_bytes, json_headers

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


async def app(scope, receive, send):
    if scope["type"] != "http":
        return
    log_probe = parse_qs(scope["query_string"].decode()).get("log_probe", [None])[0]
    if log_probe is not None:
        print(f"[log-probe] INFO functions-nested-asgi probe={log_probe}", flush=True)
        probe_logger.warning(
            "[log-probe] WARNING functions-nested-asgi probe=%s", log_probe
        )
        print(
            f"[log-probe] MULTILINE functions-nested-asgi line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE functions-nested-asgi line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(
                    f"[log-probe] ERROR functions-nested-asgi probe={log_probe}"
                )
            except RuntimeError:
                probe_logger.exception(
                    "[log-probe] EXC functions-nested-asgi probe=%s", log_probe
                )
    body = json_bytes(list(USERS.values()))
    headers = [(k.encode(), v.encode()) for k, v in json_headers(body)]
    await send({"type": "http.response.start", "status": 200, "headers": headers})
    await send({"type": "http.response.body", "body": body})
