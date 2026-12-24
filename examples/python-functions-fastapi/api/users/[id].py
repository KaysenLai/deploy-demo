# api/users/[id].py → /api/users/:id
import logging

from fastapi import FastAPI, Request

app = FastAPI()
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


# 路径原样透传，由 FastAPI 解析 {id}；平台同时把 id 注入了 query
@app.get("/api/users/{id}")
async def get_user(id: int, request: Request, log_probe: str | None = None):
    if log_probe is not None:
        print(f"[log-probe] INFO functions-fastapi-dynamic probe={log_probe}", flush=True)
        probe_logger.warning(
            "[log-probe] WARNING functions-fastapi-dynamic probe=%s", log_probe
        )
        print(
            f"[log-probe] MULTILINE functions-fastapi-dynamic line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE functions-fastapi-dynamic line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(
                    f"[log-probe] ERROR functions-fastapi-dynamic probe={log_probe}"
                )
            except RuntimeError:
                probe_logger.exception(
                    "[log-probe] EXC functions-fastapi-dynamic probe=%s", log_probe
                )
    return {"id": id, "query_id": request.query_params.get("id")}
