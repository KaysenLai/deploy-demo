# api/users.py → /api/users
import logging

from fastapi import FastAPI

app = FastAPI()
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)

USERS = [{"id": 1, "name": "alice"}, {"id": 2, "name": "bob"}]


# 平台不剥离前缀，框架内路由要写完整路径
@app.get("/api/users")
async def list_users(log_probe: str | None = None):
    if log_probe is not None:
        print(f"[log-probe] INFO functions-fastapi probe={log_probe}", flush=True)
        probe_logger.warning(
            "[log-probe] WARNING functions-fastapi probe=%s", log_probe
        )
        print(
            f"[log-probe] MULTILINE functions-fastapi line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE functions-fastapi line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(
                    f"[log-probe] ERROR functions-fastapi probe={log_probe}"
                )
            except RuntimeError:
                probe_logger.exception(
                    "[log-probe] EXC functions-fastapi probe=%s", log_probe
                )
    return USERS


@app.post("/api/users", status_code=201)
async def create_user(user: dict):
    return {"id": len(USERS) + 1, **user}
