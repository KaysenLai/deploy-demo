#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.13 + uvicorn（无数据库，内存假用户 + JWT）
set -euo pipefail
cd "$(dirname "$0")"

PORT="${PORT:-8115}"
HOST="${HOST:-0.0.0.0}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.13"
  uv venv --python 3.13 .venv
fi

echo "[run-local] installing requirements"
uv pip install --python .venv/bin/python -e .

echo "[run-local] starting uvicorn on ${HOST}:${PORT}"
exec .venv/bin/python -m uvicorn svc.main:app --host "$HOST" --port "$PORT"
