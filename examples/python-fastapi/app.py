import os
from pathlib import Path

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse

DEMO = "python-fastapi"
GREETING = "Hello from the ESA Python/Go MVP (FastAPI)."

app = FastAPI()


def read_build_id() -> str:
    build_id_file = Path(__file__).with_name("build_id.txt")
    if build_id_file.is_file():
        value = build_id_file.read_text(encoding="utf-8").strip()
        if value:
            return value
    return os.environ.get("BUILD_ID", "local-dev")


BUILD_ID = read_build_id()


def no_store(payload: dict) -> JSONResponse:
    return JSONResponse(payload, headers={"Cache-Control": "no-store"})


@app.get("/healthz")
def healthz() -> JSONResponse:
    return no_store({"status": "ok"})


@app.get("/hello")
def hello() -> JSONResponse:
    return no_store({"demo": DEMO, "build_id": BUILD_ID, "greeting": GREETING})


@app.post("/echo")
async def echo(request: Request) -> JSONResponse:
    return no_store({"received": await request.json()})
