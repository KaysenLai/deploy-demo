import os
from pathlib import Path

from flask import Flask, jsonify, request

DEMO = "python-flask"
GREETING = "Hello from the ESA Python/Go MVP (Flask)."

app = Flask(__name__)


def read_build_id() -> str:
    build_id_file = Path(__file__).with_name("build_id.txt")
    if build_id_file.is_file():
        value = build_id_file.read_text(encoding="utf-8").strip()
        if value:
            return value
    return os.environ.get("BUILD_ID", "local-dev")


BUILD_ID = read_build_id()


@app.after_request
def disable_cache(response):
    response.headers["Cache-Control"] = "no-store"
    return response


@app.get("/healthz")
def healthz():
    return jsonify(status="ok")


@app.get("/hello")
def hello():
    return jsonify(demo=DEMO, build_id=BUILD_ID, greeting=GREETING)


@app.post("/echo")
def echo():
    return jsonify(received=request.get_json(silent=True))
