#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.12 + Flask 开发服务器
set -euo pipefail
cd "$(dirname "$0")"

PORT="${PORT:-8102}"
HOST="${HOST:-0.0.0.0}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.12"
  uv venv --python 3.12 .venv
fi

echo "[run-local] installing requirements"
uv pip install --python .venv/bin/python -r requirements.txt

# 初始化 SQLite 数据库文件（models.py 中 Base.metadata.create_all 建表）
echo "[run-local] initializing sqlite database.db"
.venv/bin/python -c "import models"

echo "[run-local] starting Flask on ${HOST}:${PORT}"
exec .venv/bin/python -m flask --app app run --host "$HOST" --port "$PORT" --no-reload
