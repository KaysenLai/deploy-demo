# api/users/me.py → /api/users/me（原生 WSGI 入口，不依赖框架）
import logging
from urllib.parse import parse_qs

from api._db import current_user
from api._lib.response import json_bytes, json_headers

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


def application(environ, start_response):
    log_probe = parse_qs(environ.get("QUERY_STRING", "")).get("log_probe", [None])[0]
    if log_probe is not None:
        print(f"[log-probe] INFO functions-nested-wsgi probe={log_probe}", flush=True)
        probe_logger.warning(
            "[log-probe] WARNING functions-nested-wsgi probe=%s", log_probe
        )
        print(
            f"[log-probe] MULTILINE functions-nested-wsgi line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE functions-nested-wsgi line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(
                    f"[log-probe] ERROR functions-nested-wsgi probe={log_probe}"
                )
            except RuntimeError:
                probe_logger.exception(
                    "[log-probe] EXC functions-nested-wsgi probe=%s", log_probe
                )
    body = json_bytes(current_user())
    start_response("200 OK", json_headers(body))
    return [body]
