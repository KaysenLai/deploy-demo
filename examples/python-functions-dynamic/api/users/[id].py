# api/users/[id].py → /api/users/:id（ASGI 入口，路由参数从 query 读取）
import json
import logging
from urllib.parse import parse_qs

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


async def app(scope, receive, send):
    if scope["type"] != "http":
        return
    query = parse_qs(scope["query_string"].decode())
    log_probe = query.get("log_probe", [None])[0]
    if log_probe is not None:
        print(f"[log-probe] INFO functions-dynamic-asgi probe={log_probe}", flush=True)
        probe_logger.warning(
            "[log-probe] WARNING functions-dynamic-asgi probe=%s", log_probe
        )
        print(
            f"[log-probe] MULTILINE functions-dynamic-asgi line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE functions-dynamic-asgi line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(
                    f"[log-probe] ERROR functions-dynamic-asgi probe={log_probe}"
                )
            except RuntimeError:
                probe_logger.exception(
                    "[log-probe] EXC functions-dynamic-asgi probe=%s", log_probe
                )
    body = json.dumps(
        {"route": "/api/users/[id]", "path": scope["path"], "id": query["id"][0]}
    ).encode()
    await send(
        {
            "type": "http.response.start",
            "status": 200,
            "headers": [(b"content-type", b"application/json")],
        }
    )
    await send({"type": "http.response.body", "body": body})
